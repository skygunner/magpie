package gateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

// 105s -> 2s. A second full wait leaves only 571ms for an 800ms answer.
func TestPeerHandoff(t *testing.T) {
	for _, mode := range []string{"whole", "stream", "hint", "same"} {
		t.Run(mode, func(t *testing.T) {
			fresh(t)
			unsinkAll("b")
			t.Cleanup(func() { unsinkAll("b") })
			forgetSpeeds()
			t.Cleanup(forgetSpeeds)
			body, ct, answer, prefix := nonStreamAsk, "application/json", nonStreamOK, `{"discarded":`
			if mode == "stream" {
				prior := keepHeldAfter
				keepHeldAfter = 100 * time.Millisecond
				t.Cleanup(func() { keepHeldAfter = prior })
				body, ct, answer, prefix = streamReq("group/general"), "text/event-stream", chatStreamOK, ": discarded\n\n"
			}
			serveOn(t, "a", "ka", []string{"one", "two", "three"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				if r.Header.Get(timeoutHeader) != "" {
					t.Error("forwarded hint")
				}
				w.Header().Set("Content-Type", ct)
				if mode == "same" && strings.Contains(string(b), "three") {
					io.WriteString(w, answer)
					return
				}
				w.Header().Set("X-Request-Id", "discarded")
				io.WriteString(w, prefix)
				w.(http.Flusher).Flush()
				<-r.Context().Done()
			}))
			serveOn(t, "b", "kb", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get(timeoutHeader) != "" {
					t.Error("forwarded hint")
				}
				http.Error(w, "rate limited", 429)
			}))
			serveOn(t, "c", "kc", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get(timeoutHeader) != "" {
					t.Error("forwarded hint")
				}
				time.Sleep(800 * time.Millisecond)
				w.Header().Set("Content-Type", ct)
				io.WriteString(w, answer)
			}))
			members := []string{"a/one", "a/two", "b/m", "c/m"}
			want := "abc"
			if mode == "same" {
				members = []string{"a/one", "a/two", "a/three"}
				want = "aaa"
			}
			for _, g := range []provider.Group{
				{Name: "inner", Routing: provider.FreeExpiring, Members: members, FirstToken: 2, NonStreamTimeout: 2},
				{Name: "general", Routing: provider.Ordered, Members: []string{"group/inner"}, Affinity: provider.AffinityOff},
			} {
				if err := provider.SaveGroup(g); err != nil {
					t.Fatal(err)
				}
			}
			s := New()
			ctx, cancel := context.WithTimeout(t.Context(), 4571*time.Millisecond)
			defer cancel()
			r := httptest.NewRequestWithContext(ctx, "POST", "/v1/chat/completions", strings.NewReader(body))
			if mode == "hint" {
				r.Header.Set(timeoutHeader, "4500")
			}
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			tries := lastRoute(s).Tries
			var got string
			for _, tr := range tries {
				got += tr.ID
				t.Log(tr.ID, tr.Status, tr.Fail, tr.WaitMs, tr.Millis)
			}
			if got != want || w.Code != 200 || w.Body.String() != answer || w.Header().Get("X-Request-Id") != "" || ctx.Err() != nil {
				t.Fatalf("%s: %d %q %v", got, w.Code, w.Body, ctx.Err())
			}
			if tries[0].ProviderSwitch != (mode != "same") || tries[1].Shortened != (mode != "hint") || mode == "same" && (tries[1].Rest != nil || tries[2].Shortened || tries[2].WaitMs <= 2000) || mode == "hint" && (!tries[0].Adaptive || tries[1].BudgetMs >= tries[0].BudgetMs) {
				t.Fatalf("waits %+v", tries)
			}
		})
	}
}

func TestPeerWaitBounds(t *testing.T) {
	for _, tc := range []struct{ limit, misses, want int }{
		{105, 0, 105}, {105, 1, 84}, {105, 2, 70}, {105, 3, 70}, {105, 50, 70},
		{75, 1, 60}, {75, 9, 50}, {50, 1, 40}, {50, 2, 33}, {34, 4, 22}, {20, 3, 13}, {0, 3, 0},
	} {
		if got := afterMisses(time.Duration(tc.limit)*time.Second, tc.misses); int(got/time.Second) != tc.want {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}

func TestPeerBoundaries(t *testing.T) {
	fresh(t)
	a := candidate{p: provider.Provider{ID: "a"}, peer: new(byte)}
	b := a
	b.p.ID = "b"
	for _, change := range []func(*candidate){
		func(x *candidate) { x.peer = new(byte) }, func(x *candidate) { x.off = true }, func(x *candidate) { x.reserve = 1 }, func(x *candidate) { x.probes = []speedProbe{{lead: true, probed: true}} },
	} {
		tail := []candidate{a, b, b}
		change(&tail[1])
		if preferOtherProvider(a, tail) || tail[0].p.ID != "a" {
			t.Fatal("crossed boundary")
		}
	}
	tail := []candidate{a, b, a, b}
	if !preferOtherProvider(a, tail) || tail[0].p.ID+tail[1].p.ID+tail[2].p.ID+tail[3].p.ID != "bbaa" {
		t.Fatal("lost fallback")
	}
}

func TestPeerStoredStream(t *testing.T) {
	fresh(t)
	a := &slowStart{wait: 1200 * time.Millisecond}
	slowOn(t, "a", a)
	b := &countedOK{}
	serveOn(t, "b", "kb", []string{"m"}, b)
	if err := provider.SaveGroup(provider.Group{Name: "general", Members: []string{"a/m", "b/m"}, FirstToken: 1}); err != nil {
		t.Fatal(err)
	}
	s := New()
	code, body := postAs(t, s, "", strings.Replace(streamReq("group/general"), "{", `{"store":true,`, 1))
	tries := lastRoute(s).Tries
	if code != 200 || !strings.Contains(body, "slow answer") || len(tries) != 1 || tries[0].WaitMs != 0 || b.asks.Load() != 0 {
		t.Fatalf("stored action replayed: %d %+v", code, tries)
	}
}
