package gateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/usage"
)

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

func TestAdaptiveCandidateHandoff(t *testing.T) {
	for _, mode := range []string{"first token", "whole reply"} {
		t.Run(mode, func(t *testing.T) {
			fresh(t)
			o := &fakeObserver{watch: true, bodies: usage.WholeBodies}
			defer usage.Observe(o)()
			var first, second atomic.Int32
			body, ct, prefix, answer := nonStreamAsk, "application/json", `{"choices":[{"message":{"content":"discarded`, nonStreamOK
			if mode == "first token" {
				body, ct, prefix, answer = streamReq("group/general"), "text/event-stream", ": discarded\n\ndata: {\"choices\":[{\"delta\":{\"role\":\"assistant\"}}]}\n\n", chatStreamOK
			}
			serveOn(t, "a", "ka", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				first.Add(1)
				w.Header().Set("Content-Type", ct)
				w.Header().Set("X-Request-Id", "discarded")
				io.WriteString(w, prefix)
				w.(http.Flusher).Flush()
				<-r.Context().Done()
			}))
			serveOn(t, "b", "kb", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				second.Add(1)
				if r.Header.Values("X-Magpie-Timeout-Ms") != nil {
					t.Error("budget forwarded to fallback")
				}
				w.Header().Set("Content-Type", ct)
				io.WriteString(w, answer)
			}))
			g := provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, FirstToken: 3, NonStreamTimeout: 3}
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			s := New()
			w := budgetedChat(t, s, body, "2600")
			tries := lastRoute(s).Tries
			if w.Code != 200 || w.Body.String() != answer || w.Header().Get("X-Request-Id") != "" ||
				first.Load() != 1 || second.Load() != 1 || len(tries) != 2 ||
				tries[0].Status != 504 || tries[0].Rest != nil || tries[1].Status != 200 {
				t.Fatalf("status %d %q, calls %d/%d, tries %+v", w.Code, w.Body, first.Load(), second.Load(), tries)
			}
			rows := usage.Load(time.Time{})
			phase := "whole_reply"
			if mode == "first token" {
				phase = "first_token"
			}
			a, b := tries[0], tries[1]
			if a.Phase != phase || a.Fail != "candidate_budget" || !a.Adaptive ||
				a.BudgetMs > 2600 || a.WaitMs != a.BudgetMs/2 || b.Adaptive ||
				b.BudgetMs <= 0 || b.BudgetMs > a.BudgetMs-a.WaitMs+1 {
				t.Fatalf("waits %+v", tries)
			}
			if len(rows) != 2 || !rows[0].HandedOn || rows[0].ErrType != "candidate_budget" || rows[0].BodyOut != "" || rows[1].Status != 200 {
				t.Fatalf("usage %+v", rows)
			}
			o.mu.Lock()
			defer o.mu.Unlock()
			if len(o.attempts) != 2 || o.attempts[0].ErrType != "candidate_budget" || o.attempts[0].BodyOut != "" {
				t.Fatalf("observer %+v", o.attempts)
			}
		})
	}
}

func TestAdaptiveCandidateNoReplay(t *testing.T) {
	for _, mode := range []string{"stored", "hosted", "committed", "off", "no time"} {
		t.Run(mode, func(t *testing.T) {
			fresh(t)
			body, ms := streamReq("group/general"), "1700"
			g := provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, FirstToken: 1}
			wantFirst := int32(1)
			switch mode {
			case "stored":
				body = strings.Replace(body, "{", `{"store":true,`, 1)
			case "hosted":
				body = strings.Replace(body, "{", `{"tools":[{"type":"web_search"}],`, 1)
			case "off":
				g.FirstToken = provider.FirstTokenWait
			case "no time":
				ms, wantFirst = "50", 0
			}
			var first atomic.Int32
			serveOn(t, "a", "ka", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				first.Add(1)
				if mode == "committed" {
					w.Header().Set("Content-Type", "text/event-stream")
					io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"started\"}}]}\n\n")
					w.(http.Flusher).Flush()
				}
				<-r.Context().Done()
			}))
			b := &countedOK{}
			serveOn(t, "b", "kb", []string{"m"}, b)
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			s := New()
			w := budgetedChat(t, s, body, ms)
			r := lastRoute(s)
			if r.Status != 504 || first.Load() != wantFirst || b.asks.Load() != 0 || strings.Contains(w.Body.String(), "from b") {
				t.Fatalf("%d %q, calls %d/%d, tries %+v", w.Code, w.Body, first.Load(), b.asks.Load(), r.Tries)
			}
			if mode == "committed" && (w.Code != 200 || !strings.Contains(w.Body.String(), "started") || strings.Contains(w.Body.String(), "budget")) {
				t.Fatalf("committed reply changed: %d %q", w.Code, w.Body)
			}
			if len(r.Tries) != 1 || r.Tries[0].Fail != "request_budget" || r.Tries[0].Rest != nil ||
				mode == "committed" && r.Tries[0].Phase != "generation" || mode == "no time" && r.Tries[0].Phase != "admission" {
				t.Fatalf("tries %+v", r.Tries)
			}
		})
	}
}

func TestAdaptiveCandidateTranslatedCut(t *testing.T) {
	fresh(t)
	f := &cutChat{
		cuts:  map[int][]string{0: {chatText("kimi-k3", "first")}},
		whole: []string{chatText("kimi-k3", "second"), chatStop("kimi-k3")},
	}
	serveOn(t, "a", "k", []string{"kimi-k3"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { f.serve(t, w, r) }))
	r := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"a/kimi-k3","max_tokens":32000,"stream":true,"messages":[{"role":"user","content":"hi"}]}`))
	r.Header.Set("X-Magpie-Timeout-Ms", "150000")
	w := httptest.NewRecorder()
	New().Handler().ServeHTTP(w, r)
	if f.calls() != 1 || textOf(w.Body.String()) != "first" {
		t.Fatalf("translated reply asked %d times: %s", f.calls(), w.Body)
	}
}

func TestAdaptiveCandidateStoredRefusal(t *testing.T) {
	fresh(t)
	a := &scripted{replies: []reply{{400, "", openAIRefusal}, {200, "", nonStreamOK}}}
	scriptedOn(t, "a", provider.Chat, a)
	b := &countedOK{}
	serveOn(t, "b", "k", []string{"m"}, b)
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, NonStreamTimeout: 10}); err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(nonStreamAsk, "{", `{"store":true,"max_tokens":4096,`, 1)
	w := budgetedChat(t, New(), body, "8000")
	if a.n != 1 || b.asks.Load() != 0 || w.Code != 400 {
		t.Fatalf("store request asked %d/%d times: %d %s", a.n, b.asks.Load(), w.Code, w.Body)
	}
}

func TestAdaptiveCandidateCanceledDuringGeneration(t *testing.T) {
	fresh(t)
	forgetSpeeds()
	t.Cleanup(forgetSpeeds)
	var asks atomic.Int32
	serveOn(t, "a", "k", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		asks.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: "+chatText("m", "started")+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	b := &countedOK{}
	serveOn(t, "b", "k", []string{"m"}, b)
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, FirstToken: 90}); err != nil {
		t.Fatal(err)
	}
	s := New()
	for range 3 {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		r := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(streamReq("group/general")))
		r.Header.Set("X-Magpie-Timeout-Ms", "150000")
		w := &goneOnWord{httptest.NewRecorder(), cancel, "started"}
		s.Handler().ServeHTTP(w, r)
		cancel()
		tries := lastRoute(s).Tries
		if !strings.Contains(w.Body.String(), "started") || len(tries) != 1 || tries[0].Status != 499 ||
			tries[0].Fail != failCanceled || tries[0].Phase != "generation" || tries[0].Rest != nil {
			t.Fatalf("canceled: %s, tries %+v", w.Body, tries)
		}
	}
	if asks.Load() != 3 || b.asks.Load() != 0 {
		t.Fatalf("calls %d/%d", asks.Load(), b.asks.Load())
	}
	if recentlySlow(candidate{rest: "a", model: "m"}, time.Now()) {
		t.Fatal("client cancellation taught the router a slow answer")
	}
}

func TestAdaptiveCandidateShare(t *testing.T) {
	for _, tc := range []struct{ limit, left, n, want int }{
		{0, 150, 3, 0}, {34, 150, 16, 34}, {50, 150, 16, 50},
		{90, 150, 16, 50}, {90, 150, 2, 75}, {90, 150, 1, 90},
		{90, 24, 16, 12}, {90, 19, 16, 90}, {3, 2, 2, 1},
	} {
		got := sharedWait(time.Duration(tc.limit)*time.Second, time.Duration(tc.left)*time.Second, tc.n)
		if got != time.Duration(tc.want)*time.Second {
			t.Errorf("%+v: wait %v", tc, got)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		w := httptest.NewRecorder()
		h := newHoldWriter(w, true)
		h.streams, h.stop = true, stop
		h.alive = &keptAlive{proto: provider.Chat, deferHeaders: true}
		cs := []candidate{{model: "a"}, {model: "b"}, {model: "c"}}
		if n := availableTries([]candidate{cs[0], cs[0], cs[1], cs[1], {model: "d", off: true}, {model: "e", reserve: 1}}); n != 2 {
			t.Fatalf("got %d usable choices", n)
		}
		test := newHoldWriter(w, true)
		if test.limitWait(50*time.Second, start.Add(groupBudget), start, 150*time.Second-time.Millisecond, cs) ||
			test.firstWait != 50*time.Second || test.budgeted {
			t.Fatalf("ordinary member clock changed to %v", test.firstWait)
		}
		if !h.limitWait(90*time.Second, start.Add(groupBudget), start, 150*time.Second, cs) {
			t.Fatal("no share")
		}
		end := h.watch()
		<-ctx.Done()
		end()
		if !h.slow || h.budgeted || time.Since(start) != 50*time.Second || h.alive.sent || w.Body.Len() > 0 {
			t.Fatalf("stopped at %v, slow %t, group %t, sent %t, body %s", time.Since(start), h.slow, h.budgeted, h.alive.sent, w.Body)
		}
	})
}
