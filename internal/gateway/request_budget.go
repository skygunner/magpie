package gateway

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"
)

const timeoutHeader = "X-Magpie-Timeout-Ms"

var errRequestBudget = errors.New("request time budget exhausted")

type requestBudgetKey struct{}

// Consume even invalid hints before a header log, plugin or remote gateway
// can see them. A parent with an earlier deadline keeps its own cause.
func takeRequestBudget(r *http.Request) (*http.Request, context.CancelFunc) {
	values := r.Header.Values(timeoutHeader)
	r.Header.Del(timeoutHeader)
	if len(values) != 1 || wantsSocket(r) {
		return r, nil
	}
	ms, err := strconv.ParseUint(values[0], 10, 64)
	if err != nil || ms == 0 || ms > math.MaxInt64/uint64(time.Millisecond) {
		return r, nil
	}
	ctx, cancel := context.WithTimeoutCause(r.Context(), time.Duration(ms)*time.Millisecond, errRequestBudget)
	end, _ := ctx.Deadline()
	return r.WithContext(context.WithValue(ctx, requestBudgetKey{}, end)), cancel
}

// requestEnd is shared by every attempt, zero for an ordinary client.
func requestEnd(ctx context.Context) time.Time {
	end, _ := ctx.Value(requestBudgetKey{}).(time.Time)
	return end
}

const failRequestBudget = "request_budget"
