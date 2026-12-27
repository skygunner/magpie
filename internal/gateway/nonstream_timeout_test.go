package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/usage"
)

const nonStreamAsk = `{"model":"group/general","stream":false,"messages":[{"role":"user","content":"hi"}]}`
const nonStreamOK = `{"id":"ok","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"fallback answered"},"finish_reason":"stop"}]}`

// MAGPIE-1227-RESILIENCE. Scale a client's 150s and a member's 50s to 3s and 1s.
func TestNonStreamTimeoutFallsBack(t *testing.T) {
	for _, stall := range []string{"no headers", "headers only", "drip"} {
		t.Run(stall, func(t *testing.T) {
			fresh(t)
			o := &fakeObserver{watch: true, bodies: usage.WholeBodies}
			defer usage.Observe(o)()
			var first, second atomic.Int32
			gone := make(chan struct{})
			serveOn(t, "a", "k", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				if first.Add(1) == 1 {
					defer close(gone)
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Request-Id", "discarded-header")
				if stall != "no headers" {
					w.(http.Flusher).Flush()
				}
				if stall == "drip" {
					io.WriteString(w, `{"choices":[{"message":{"content":"discarded-body`)
					w.(http.Flusher).Flush()
					for r.Context().Err() == nil {
						select {
						case <-r.Context().Done():
						case <-time.After(100 * time.Millisecond):
							io.WriteString(w, "x")
							w.(http.Flusher).Flush()
						}
					}
				}
				<-r.Context().Done()
			}))
			serveOn(t, "b", "k", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				second.Add(1)
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, nonStreamOK)
			}))
			var g provider.Group
			if err := json.Unmarshal([]byte(`{"name":"general","members":["a/m","b/m"],"routing":"order","firstToken":34,"nonStreamTimeout":1}`), &g); err != nil {
				t.Fatal(err)
			}
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			s := New()
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			req := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(nonStreamAsk))
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, req)
			tries := s.trace.routes[len(s.trace.routes)-1].Tries
			if ctx.Err() != nil || w.Code != 200 || w.Body.String() != nonStreamOK || w.Header().Get("X-Request-Id") != "" || first.Load() != 1 || second.Load() != 1 {
				t.Fatalf("client %v, got %d %q, calls %d/%d, tries %+v", ctx.Err(), w.Code, w.Body.String(), first.Load(), second.Load(), tries)
			}
			select {
			case <-gone:
			case <-ctx.Done():
				t.Fatal("first upstream still running")
			}
			if len(tries) != 2 || tries[0].Status != 504 || tries[0].Fail != "nonstream_timeout" || tries[0].Rest == nil || tries[1].Status != 200 {
				t.Fatalf("tries %+v", tries)
			}
			recs := usage.Load(time.Time{})
			if len(recs) != 2 || recs[0].Status != 504 || recs[0].ErrType != "nonstream_timeout" || !recs[0].HandedOn || recs[1].Status != 200 {
				t.Fatalf("usage %+v", recs)
			}
			o.mu.Lock()
			defer o.mu.Unlock()
			if len(o.attempts) != 2 || o.attempts[0].ErrType != "nonstream_timeout" || o.attempts[0].BodyOut != "" ||
				len(o.rows) != 2 || o.rows[0].BodyOut != "" || o.rows[1].BodyOut != nonStreamOK {
				t.Fatalf("observer got %+v and %+v", o.attempts, o.rows)
			}
		})
	}
}

// A non-streaming client can reach a Chat group through another wire API.
func TestNonStreamTimeoutTranslated(t *testing.T) {
	for _, tc := range []struct{ name, path, body string }{
		{"Responses", "/v1/responses", `{"model":"group/general","store":false,"input":"hi"}`},
		{"Gemini", "/v1beta/models/group/general:generateContent", `{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`},
		{"Messages", "/v1/messages", `{"model":"group/general","max_tokens":200,"messages":[{"role":"user","content":"hi"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fresh(t)
			a, b := newHeldModel(), &scripted{replies: []reply{{200, "", nonStreamOK}}}
			serveOn(t, "a", "k", []string{"m"}, a)
			scriptedOn(t, "b", provider.Chat, b)
			if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, NonStreamTimeout: 1}); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			w := httptest.NewRecorder()
			New().Handler().ServeHTTP(w, httptest.NewRequestWithContext(ctx, "POST", tc.path, strings.NewReader(tc.body)))
			if w.Code != 200 || !strings.Contains(w.Body.String(), "fallback answered") || a.asks.Load() != 1 || b.n != 1 {
				t.Fatalf("%d %q, calls %d/%d", w.Code, w.Body, a.asks.Load(), b.n)
			}
		})
	}
}

func TestNonStreamTimeoutSafeRequests(t *testing.T) {
	r := agentTurn(httptest.NewRequest("POST", "/v1/chat/completions", nil))
	for _, tc := range []struct {
		proto provider.Protocol
		body  string
		safe  bool
	}{
		{provider.Chat, `{"tools":[{"type":"function","function":{"name":"write"}}]}`, true},
		{provider.Responses, `{"store":false,"previous_response_id":null,"tools":[{"type":"function","name":"write"}]}`, true},
		{provider.Anthropic, `{"tools":[{"name":"write","input_schema":{}}]}`, true},
		{provider.Anthropic, `{"tools":[{"type":"custom","name":"write"}]}`, true},
		{provider.Gemini, `{"tools":[{"functionDeclarations":[{"name":"write"}]}]}`, true},
		{provider.Gemini, `{"tools":[{"function_declarations":[{"name":"write"}]}]}`, true},
		{provider.Chat, `{"store":true}`, false},
		{provider.Chat, `{"web_search_options":{}}`, false},
		{provider.Responses, `{"background":true}`, false},
		{provider.Responses, `{"conversation":"conv_1"}`, false},
		{provider.Responses, `{"previous_response_id":"resp_1"}`, false},
		{provider.Responses, `{"tools":[{"type":"function"},{"type":"mcp"}]}`, false},
		{provider.Anthropic, `{"mcp_servers":[{}]}`, false},
		{provider.Anthropic, `{"tools":[{"type":"code_execution_20250522","name":"code_execution"}]}`, false},
		{provider.Gemini, `{"tools":[{"functionDeclarations":[],"codeExecution":{}}]}`, false},
		{provider.Chat, `{"tools":{}}`, false},
	} {
		if got := canRetryNonStream(r, tc.proto, provider.Provider{}, []byte(tc.body)); got != tc.safe {
			t.Errorf("%s %s: safe = %v", tc.proto, tc.body, got)
		}
	}
	for _, p := range []provider.Provider{
		{ExtraBody: provider.ExtraBody{"!background": json.RawMessage("true")}},
		{Account: &provider.Account{Agent: "claude"}},
	} {
		if canRetryNonStream(r, provider.Chat, p, []byte(nonStreamAsk)) {
			t.Fatal("stateful upstream is retryable")
		}
	}
}

// Both candidates need the same key's one slot. The inner group's shorter
// deadline must release it, and the rest must apply only to the first model.
func TestNonStreamTimeoutReleasesLane(t *testing.T) {
	fresh(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if modelOf(b) == "slow" {
			<-r.Context().Done()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, nonStreamOK)
	}))
	defer up.Close()
	one := 1
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Chat: up.URL + "/v1", Models: []string{"slow", "fast"}, MaxConcurrency: &one, QueueWait: 1}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SaveGroup(provider.Group{Name: "inner", Members: []string{"a/slow"}, NonStreamTimeout: 1}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"group/inner", "a/fast"}, Routing: provider.Ordered, NonStreamTimeout: 10}); err != nil {
		t.Fatal(err)
	}
	s := New()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ask := strings.Replace(nonStreamAsk, "{", `{"tools":[{"type":"function","function":{"name":"write"}}],`, 1)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(ask)))
	tries := s.trace.routes[0].Tries
	if w.Code != 200 || w.Body.String() != nonStreamOK || len(tries) != 2 || tries[0].Rest == nil ||
		tries[0].Rest.Key != "a/slow" || tries[1].Model != "fast" || tries[1].Status != 200 {
		t.Fatalf("shared slot: %d %q, tries %+v", w.Code, w.Body, tries)
	}
}

// Messages writes the headers and fragments to the gateway's writer as
// they arrive. Only a reply that writer is still holding may be replaced.
func TestNonStreamTimeoutBeforeCommit(t *testing.T) {
	const ask = `{"model":"group/general","max_tokens":100,"messages":[{"role":"user","content":"hi"}]}`
	const first = `{"type":"message","role":"assistant","content":[{"type":"text","text":"from a"}],"stop_reason":"end_turn"}`
	const next = `{"type":"message","role":"assistant","content":[{"type":"text","text":"from b"}],"stop_reason":"end_turn"}`
	for _, name := range []string{"held", "committed", "hosted tool"} {
		t.Run(name, func(t *testing.T) {
			fresh(t)
			ct, body := "application/json", ask
			if name == "committed" {
				ct = "text/plain"
			} else if name == "hosted tool" {
				body = strings.Replace(ask, "{", `{"tools":[{"type":"code_execution_20250522","name":"code_execution"}],`, 1)
			}
			o := &fakeObserver{watch: true, bodies: usage.WholeBodies}
			defer usage.Observe(o)()
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", ct)
				w.Header().Set("Request-Id", "first")
				io.WriteString(w, first[:len(first)-1])
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
				case <-time.After(1300 * time.Millisecond):
					io.WriteString(w, "}")
				}
			}))
			defer up.Close()
			if err := provider.Save(provider.Provider{ID: "a", Name: "A", Models: []string{"m"}, Key: "k", Anthropic: up.URL}); err != nil {
				t.Fatal(err)
			}
			b := &scripted{replies: []reply{{200, "", next}}}
			scriptedOn(t, "b", provider.Anthropic, b)
			if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, NonStreamTimeout: 1}); err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			New().Handler().ServeHTTP(w, httptest.NewRequest("POST", "/v1/messages", strings.NewReader(body)))
			if name == "held" {
				if w.Code != 200 || w.Body.String() != next || w.Header().Get("Request-Id") != "" || b.n != 1 {
					t.Fatalf("held: %d %s, b asked %d times", w.Code, w.Body, b.n)
				}
				o.mu.Lock()
				defer o.mu.Unlock()
				if len(o.attempts) != 2 || o.attempts[0].BodyOut != "" || len(o.rows) != 2 || o.rows[0].BodyOut != "" {
					t.Fatalf("partial body kept: %+v, %+v", o.attempts, o.rows)
				}
			} else if w.Code != 200 || w.Body.String() != first || w.Header().Get("Request-Id") != "first" || b.n != 0 {
				t.Fatalf("original reply: %d %s, b asked %d times", w.Code, w.Body, b.n)
			}
		})
	}
}

func TestNonStreamTimeoutLastAndBudget(t *testing.T) {
	for _, tc := range []struct {
		name   string
		budget time.Duration
		tries  int
		code   int
	}{
		{"first out of time", 200 * time.Millisecond, 1, 504},
		{"last out of time", 1600 * time.Millisecond, 2, 504},
		{"last takes more than one second", 4 * time.Second, 2, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fresh(t)
			was := groupBudget
			groupBudget = tc.budget
			t.Cleanup(func() { groupBudget = was })
			a := newHeldModel()
			serveOn(t, "a", "k", []string{"m"}, a)
			var second atomic.Int32
			serveOn(t, "b", "k", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				second.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Request-Id", "last-partial")
				io.WriteString(w, nonStreamOK[:len(nonStreamOK)-1])
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
				case <-time.After(1300 * time.Millisecond):
					io.WriteString(w, "}")
				}
			}))
			if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, NonStreamTimeout: 1}); err != nil {
				t.Fatal(err)
			}
			s := New()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(nonStreamAsk)))
			code, body := w.Code, w.Body.String()
			tries := s.trace.routes[0].Tries
			if code != tc.code || len(tries) != tc.tries || a.asks.Load() != 1 || int(second.Load()) != tc.tries-1 {
				t.Fatalf("%d %s, calls %d/%d, tries %+v", code, body, a.asks.Load(), second.Load(), tries)
			}
			last := tries[len(tries)-1]
			if code == 504 {
				rows := usage.Load(time.Time{})
				if !strings.Contains(body, "budget") || strings.Contains(body, "fallback answered") || w.Header().Get("X-Request-Id") != "" ||
					last.Fail != failGroupBudget || last.Rest != nil ||
					len(rows) != tc.tries || rows[len(rows)-1].ErrType != failGroupBudget {
					t.Fatalf("budget: %s, tries %+v, usage %+v", body, tries, rows)
				}
			} else if body != nonStreamOK || last.Rest != nil {
				t.Fatalf("last: %s, tries %+v", body, tries)
			}
		})
	}
}

func TestNonStreamTimeoutWaitsForAnswer(t *testing.T) {
	for _, name := range []string{"unset", "reasoning", "one candidate", "direct", "pass errors", "pass 504", "stored"} {
		t.Run(name, func(t *testing.T) {
			fresh(t)
			var first atomic.Int32
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				first.Add(1)
				select {
				case <-r.Context().Done():
				case <-time.After(1200 * time.Millisecond):
					w.Header().Set("Content-Type", "application/json")
					io.WriteString(w, chatOK)
				}
			}))
			defer up.Close()
			p := provider.Provider{ID: "a", Name: "A", Models: []string{"m"}, Key: "k", Chat: up.URL + "/v1", FirstToken: 1}
			g := provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, FirstToken: 1, NonStreamTimeout: 1}
			ask := nonStreamAsk
			switch name {
			case "unset":
				g.NonStreamTimeout = 0
			case "reasoning":
				g.NonStreamTimeout = 2
			case "one candidate":
				g.Members = g.Members[:1]
			case "direct":
				ask = strings.Replace(ask, "group/general", "a/m", 1)
				p.Keys = []provider.KeyAccount{{Key: "k2"}}
			case "pass errors":
				p.PassErrors = true
			case "pass 504":
				p.PassCodes = "504"
			case "stored":
				ask = strings.Replace(ask, "{", `{"store":true,`, 1)
			}
			if err := provider.Save(p); err != nil {
				t.Fatal(err)
			}
			b := &scripted{replies: []reply{{200, "", nonStreamOK}}}
			scriptedOn(t, "b", provider.Chat, b)
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			s := New()
			code, body := postAs(t, s, "", ask)
			if code != 200 || body != chatOK || first.Load() != 1 || b.n != 0 || len(s.trace.routes[0].Tries) != 1 {
				t.Fatalf("%d %q, calls %d/%d, tries %+v", code, body, first.Load(), b.n, s.trace.routes[0].Tries)
			}
		})
	}
}

func TestNonStreamTimeoutClientCancel(t *testing.T) {
	fresh(t)
	a, b := newHeldModel(), &scripted{replies: []reply{{200, "", nonStreamOK}}}
	serveOn(t, "a", "k", []string{"m"}, a)
	scriptedOn(t, "b", provider.Chat, b)
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, NonStreamTimeout: 10}); err != nil {
		t.Fatal(err)
	}
	s := New()
	for range 3 {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			defer close(done)
			req := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(nonStreamAsk))
			s.Handler().ServeHTTP(httptest.NewRecorder(), req)
		}()
		select {
		case <-a.arrived:
		case <-done:
			t.Error("first candidate skipped after a client cancellation")
		case <-time.After(3 * time.Second):
			t.Error("first candidate never called")
		}
		cancel()
		<-done
		tries := s.trace.routes[len(s.trace.routes)-1].Tries
		if len(tries) != 1 || tries[0].Status != 499 || tries[0].Fail != failCanceled || tries[0].Rest != nil {
			t.Fatalf("tries %+v", tries)
		}
	}
	if _, rested := restOf("a/m"); rested || a.asks.Load() != 3 || b.n != 0 {
		t.Fatalf("rest %v, calls %d/%d", rested, a.asks.Load(), b.n)
	}
	if rows := usage.Load(time.Time{}); len(rows) != 3 || !rows[2].Canceled() {
		t.Fatalf("usage %+v", rows)
	}
}

func TestNonStreamTimeoutConcurrentRecovery(t *testing.T) {
	fresh(t)
	var first, second atomic.Int32
	var ready atomic.Bool
	serveOn(t, "a", "k", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		first.Add(1)
		if !ready.Load() {
			<-r.Context().Done()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, chatOK)
	}))
	serveOn(t, "b", "k", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		second.Add(1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, nonStreamOK)
	}))
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered, Affinity: provider.AffinitySession, NonStreamTimeout: 1}); err != nil {
		t.Fatal(err)
	}
	s := New()
	ask := func(session, want string) {
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		req := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(nonStreamAsk))
		req.Header.Set("x-session-id", session)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		if w.Code != 200 || w.Body.String() != want {
			t.Errorf("session %s: %d %q, want %s", session, w.Code, w.Body.String(), want)
		}
	}
	var wg sync.WaitGroup
	for _, session := range []string{"one", "two", "three", "four"} {
		wg.Go(func() { ask(session, nonStreamOK) })
	}
	wg.Wait()
	if rest, ok := restOf("a/m"); !ok || rest.Failures != 1 || rest.Why != failSlow || first.Load() != 4 || second.Load() != 4 {
		t.Fatalf("rest %+v, calls %d/%d", rest, first.Load(), second.Load())
	}
	ready.Store(true)
	ask("while resting", nonStreamOK)
	restingUntil.Lock()
	restingUntil.m["a/m"] = time.Now().Add(-time.Second)
	restingUntil.Unlock()
	ask("one", nonStreamOK) // session stays with the one that answered
	ask("new", chatOK)
	if _, ok := restOf("a/m"); ok || first.Load() != 5 || second.Load() != 6 {
		t.Fatalf("still resting %v, calls %d/%d", ok, first.Load(), second.Load())
	}
}
