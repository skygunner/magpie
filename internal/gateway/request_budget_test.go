package gateway

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/usage"
)

func TestRequestBudgetHeader(t *testing.T) {
	const header = "X-Magpie-Timeout-Ms"
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct {
			values []string
			want   time.Duration
		}{
			{[]string{"150000"}, 150 * time.Second},
			{[]string{"0007"}, 7 * time.Millisecond},
			{[]string{"150001"}, 150 * time.Second},
			{nil, 0}, {[]string{""}, 0}, {[]string{"0"}, 0},
			{[]string{"-3"}, 0}, {[]string{"+3"}, 0}, {[]string{"1.5"}, 0},
			{[]string{"1s"}, 0}, {[]string{"2, 1"}, 0}, {[]string{"2", "1"}, 0},
			{[]string{"9223372036855"}, 0}, {[]string{"18446744073709551616"}, 0},
		} {
			r := httptest.NewRequest("POST", "/v1/chat/completions", nil)
			for _, v := range tc.values {
				r.Header.Add(header, v)
			}
			if len(tc.values) == 1 && tc.values[0] == "150001" {
				ctx, cancel := context.WithTimeout(r.Context(), tc.want)
				defer cancel()
				r = r.WithContext(ctx)
			}
			socketEntry(retryCapped(headerLogged(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				d, ok := r.Context().Deadline()
				if r.Header.Values(header) != nil || headerLogOf(r.Context()).in.Values(header) != nil ||
					ok != (tc.want > 0) || ok && time.Until(d) != tc.want {
					t.Errorf("%q: deadline %v, header %q", tc.values, d, r.Header.Values(header))
				}
			})))).ServeHTTP(httptest.NewRecorder(), r)
		}
	})
}

func TestRequestBudgetIncludesUploadAndQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, committed := range []bool{false, true} {
			r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader("{}"))
			r.Header.Set("X-Magpie-Timeout-Ms", "150000")
			w := httptest.NewRecorder()
			start := time.Now()
			socketEntry(retryCapped(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(120 * time.Second)
				var deadlines []time.Time
				_, _, err := readBoundedRequestBody(deadlineRecorder{w, &deadlines}, r, requestLimits{})
				if err != nil || len(deadlines) < 3 || !deadlines[len(deadlines)-1].IsZero() {
					t.Fatalf("upload deadlines %v, error %v", deadlines, err)
				}
				for _, d := range deadlines[:len(deadlines)-1] {
					if d.Sub(start) != 150*time.Second {
						t.Fatalf("upload reset the budget to %v", d.Sub(start))
					}
				}
				if committed {
					io.WriteString(w, "already sent")
				}
				<-r.Context().Done()
			}))).ServeHTTP(w, r)
			if time.Since(start) != 150*time.Second || committed && (w.Code != 200 || w.Body.String() != "already sent") || !committed && w.Code != 504 {
				t.Fatalf("committed %v, response %d %q after %v", committed, w.Code, w.Body, time.Since(start))
			}
		}
	})
}

func TestRequestBudgetSocketUpload(t *testing.T) {
	fresh(t)
	gw := httptest.NewServer(New().Handler())
	defer gw.Close()
	conn, err := net.Dial("tcp", strings.TrimPrefix(gw.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	io.WriteString(conn, "POST /v1/chat/completions HTTP/1.1\r\nHost: localhost\r\nX-Magpie-Timeout-Ms: 60\r\nContent-Length: 20\r\n\r\n{")
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 504 {
		t.Fatalf("budget expired during upload: %d", res.StatusCode)
	}
}

func TestRequestBudgetQueue(t *testing.T) {
	fresh(t)
	v := &countedOK{}
	up := httptest.NewServer(v)
	defer up.Close()
	one := 1
	p := provider.Provider{ID: "a", Name: "A", Key: "k", Chat: up.URL + "/v1", Models: []string{"m"}, MaxConcurrency: &one, QueueWait: 3}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	s := New()
	key := "a#" + provider.KeyID("k")
	release, ok := s.lanes.acquire(t.Context(), key, 1)
	if !ok {
		t.Fatal("lane unavailable")
	}
	defer release()
	w := budgetedChat(t, s, streamReq("a/m"), "300")
	tries := lastRoute(s).Tries
	if w.Code != 504 || v.asks.Load() != 0 || s.Lanes()[key].Waiting != 0 || len(tries) != 1 ||
		tries[0].Phase != "admission" || tries[0].Fail != "request_budget" || tries[0].Rest != nil {
		t.Fatalf("status %d, calls %d, tries %+v", w.Code, v.asks.Load(), tries)
	}
}

func TestRequestBudgetPassErrors(t *testing.T) {
	fresh(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if r.Header.Values("X-Magpie-Timeout-Ms") != nil {
			t.Error("request budget forwarded")
		}
		<-r.Context().Done()
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Models: []string{"m"}, Chat: up.URL + "/v1", PassErrors: true}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(strings.Replace(budgetTestBody, "group/general", "a/m", 1)))
	r.Header.Set("X-Magpie-Timeout-Ms", "750")
	w := httptest.NewRecorder()
	s := New()
	s.Handler().ServeHTTP(w, r)
	if w.Code != 504 || !strings.Contains(w.Body.String(), "budget") {
		t.Fatalf("pass errors: %d %s", w.Code, w.Body)
	}
}

func TestRequestBudgetStopsHeldReply(t *testing.T) {
	fresh(t)
	a, b := newHeldModel(), &countedOK{}
	serveOn(t, "a", "ka", []string{"m"}, a)
	serveOn(t, "b", "kb", []string{"m"}, b)
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered}); err != nil {
		t.Fatal(err)
	}
	s := New()
	h := s.Handler()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(budgetTestBody))
	r.Header.Set("X-Magpie-Timeout-Ms", "750")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	route := lastRoute(s)
	rows := usage.Load(time.Time{})
	if w.Code != 504 || ctx.Err() != nil || a.asks.Load() != 1 || b.asks.Load() != 0 ||
		route.Status != 504 || route.Canceled || len(route.Tries) != 1 ||
		route.Tries[0].Fail != "request_budget" || route.Tries[0].Rest != nil ||
		len(rows) != 1 || rows[0].ErrType != "request_budget" {
		t.Fatalf("status %d (%s), calls %d/%d, tries %+v, rows %+v", w.Code, w.Body, a.asks.Load(), b.asks.Load(), route.Tries, rows)
	}
}
func budgetedChat(t *testing.T, s *Server, body, ms string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(body))
	r.Header.Set("X-Magpie-Timeout-Ms", ms)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if ctx.Err() != nil {
		t.Fatal("client gave up")
	}
	return w
}

const budgetTestBody = `{"model":"group/general","stream":false,"messages":[{"role":"user","content":"hi"}]}`
