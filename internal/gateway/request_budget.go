package gateway

import (
	"context"
	"errors"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"
)

const timeoutHeader = "X-Magpie-Timeout-Ms"

var errRequestBudget = errors.New("request time budget exhausted")

type requestBudgetKey struct{}
type noReplayKey struct{}

// Even a protocol repair inside one attempt would send the action twice.
func noReplay(ctx context.Context) bool { return ctx.Value(noReplayKey{}) != nil }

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

// Leave a little time to return an error instead of starting a new call.
const dispatchRoom = 100 * time.Millisecond

// Share the remaining time with at most two other plausible answers.
// A large group must not turn every wait into a few seconds. Short limits
// set by the operator scale down the minimum useful share as well.
func sharedWait(limit, left time.Duration, candidates int) time.Duration {
	if limit <= 0 || candidates < 2 {
		return limit
	}
	least := min(clientRoom, limit/3)
	if left < 2*least {
		return limit
	}
	if candidates == 2 || left < 3*least {
		return min(limit, left/2)
	}
	return min(limit, left/3)
}

// Count only alternatives the current plan can use, without advancing
// a probe or taking any slots. Admission still decides who goes next.
func availableTries(cs []candidate) int {
	first, second := cs[0].restID(), ""
	for _, c := range cs[1:] {
		id := c.restID()
		if c.reserve != 0 || c.off || id == first || id == second || resting(c) {
			continue
		}
		if second != "" {
			return 3
		}
		second = id
	}
	if second != "" {
		return 2
	}
	return 1
}

// Start the member clock after admission. Only a whole reply's final
// candidate gets the whole walk. The client's deadline runs independently
// through generation, including after a stream has started.
func (h *holdWriter) limitWait(limit time.Duration, walkEnd, now time.Time, remaining time.Duration, cs []candidate) bool {
	h.firstWait = limit
	if walkEnd.IsZero() {
		return false
	}
	left := walkEnd.Sub(now)
	if left <= 0 || remaining > 0 && left < dispatchRoom {
		h.slow, h.budgeted = true, true
		return false
	}
	if !h.streams && len(cs) == 1 {
		h.firstWait, h.budgeted = left, true
		return false
	}
	if remaining > 0 && len(cs) > 1 {
		// A few milliseconds of local work must not turn the configured
		// 50s of a 150s call into a different kind of failure.
		if wait := sharedWait(limit, min(remaining, left), availableTries(cs)); wait+dispatchRoom < limit {
			// Upload time counts against a share, never against a model rest.
			h.firstWait, h.sending = wait, nil
			return true
		}
	}
	if left <= limit {
		h.firstWait, h.budgeted = left, true
	}
	h.firstBy = walkEnd
	return false
}

// Keep every fallback. Only the adjacent tied run in this leaf can move.
func preferOtherProvider(c candidate, tail []candidate) bool {
	if c.peer == nil || probedOrder([]candidate{c}) || len(tail) == 0 || tail[0].p.ID != c.p.ID {
		return false
	}
	n := 0
	for _, x := range tail {
		if x.peer != c.peer || x.off || x.reserve != 0 || resting(x) || probeLead(&x) {
			break
		}
		n++
	}
	if n < 2 {
		return false
	}
	sort.SliceStable(tail[:n], func(i, j int) bool { return tail[i].p.ID != c.p.ID && tail[j].p.ID == c.p.ID })
	return tail[0].p.ID != c.p.ID
}

// A missed candidate tells us little about the next provider. Reserve
// four fifths on the first handoff and never go below two thirds on
// later ones. Explicit deadline shares and the final member are separate.
func afterMisses(limit time.Duration, misses int) time.Duration {
	if misses <= 0 || limit <= 0 {
		return limit
	}
	if misses == 1 {
		return limit - limit/5
	}
	return limit - limit/3
}
