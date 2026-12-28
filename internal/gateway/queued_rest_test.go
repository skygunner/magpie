package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

func queueSeat(t *testing.T) candidate {
	t.Helper()
	fresh(t)
	old := allowances
	t.Cleanup(func() { allowances = old })
	allowances = func(string) map[string]provider.Allowance { return nil }
	return candidate{p: provider.Provider{ID: "qoder-cn", Account: &provider.Account{Agent: "qoder-cn", User: "me@example.com"}}, model: "efficient"}
}

// #3213: from the first refusal the queue is this model's. Neither a
// second try in the same rest nor a sibling answering counts it again.
func TestQueuedModelRestsAlone(t *testing.T) {
	c := queueSeat(t)
	sibling := c
	sibling.model = "other"
	s := &Server{}
	ask := func() Rest {
		return s.restAfterMarked(c, 503, nil, []byte("Qoder: Qoder queued the request for efficient (this plan's queue: p3); try again in 30s"), false)
	}
	for _, want := range []int{1, 1, 2} {
		if want == 2 {
			restingUntil.Lock()
			restingUntil.m[c.restID()] = time.Now().Add(-time.Second)
			restingUntil.Unlock()
		}
		r := ask()
		if r.Key != c.restID() || r.Model != c.model || r.Why != failOther || r.By != "backoff" || r.Failures != want || !restNear(time.Until(r.Until), time.Duration(want)*time.Minute, 5*time.Second) {
			t.Fatalf("want rung %d on %s alone, got %+v", want, c.restID(), r)
		}
		routed.Lock()
		n := routed.failures[c.restKey()]
		routed.Unlock()
		if _, ok := restOf(c.restKey()); ok || n != 0 {
			t.Fatalf("queue counted against account: resting=%v failures=%d", ok, n)
		}
		servedCandidate(&sibling, 1)
		if _, ok := restOf(c.restID()); !ok {
			t.Fatal("sibling's answer released the queue")
		}
	}
	servedCandidate(&c, 1)
	if _, ok := restOf(c.restID()); ok {
		t.Fatal("still resting after its own answer")
	}
	if r := ask(); r.Failures != 1 {
		t.Fatalf("after its own answer: %+v", r)
	}
}

func TestQueuedModelScope(t *testing.T) {
	for _, x := range []struct {
		name, model, body string
		code              int
		alone             bool
	}{
		{"plugin", "dfmodel", `{"error":{"message":"Qoder queued the request for dfmodel (this plan's queue: p4, 1 ahead); try again in 60s (the queue hasn't moved in 5 minutes with nothing ahead)","type":"qoder_error","code":503}}`, 503, true},
		{"busy with queue", "efficient", `{"error":{"message":"Qoder is busy for efficient (this plan's queue: p3); try again in 30s"}}`, 503, true},
		{"relay", "org/foo:free", "Relay queued the request for org/foo:free; try again", 502, true},
		{"ordinary", "efficient", "upstream error", 503, false},
		{"unnamed", "efficient", "queued the request", 503, false},
		{"no model", "", "Qoder queued the request for efficient", 503, false},
		{"suffix", "efficient", "Qoder queued the request for efficient-plus", 503, false},
		{"different namespace", "foo", "Relay queued the request for org/foo", 503, false},
		{"wrong model", "efficient", "Qoder queued the request for other (this plan's queue: p3); efficient", 503, false},
		{"busy alone", "efficient", "Qoder is busy for efficient", 503, false},
		{"queue alone", "efficient", "this plan's queue: p3", 503, false},
		{"negative", "efficient", "Qoder has not queued the request for efficient", 503, false},
		{"never", "efficient", "Never queued the request for efficient", 503, false},
		{"negated", "efficient", "Not queued the request for efficient", 503, false},
		{"empty plan", "efficient", "Relay is busy for efficient (this plan's queue: )", 503, false},
		{"model variant", "foo", "Relay queued the request for foo:free", 503, false},
		{"echo", "efficient", `{"error":{"message":"upstream error"},"request":{"message":"Qoder queued the request for efficient"}}`, 503, false},
		{"not 5xx", "efficient", "Qoder queued the request for efficient", 403, false},
	} {
		t.Run(x.name, func(t *testing.T) {
			fresh(t)
			c := candidate{p: provider.Provider{ID: "relay"}, model: x.model, rest: "relay#key"}
			r := (&Server{}).restAfterMarked(c, x.code, nil, []byte(x.body), false)
			want := c.restKey()
			if x.alone {
				want = c.restID()
			}
			if r.Key != want {
				t.Fatalf("want %q, got %+v", want, r)
			}
		})
	}
}

func TestQueuedModelPrecedence(t *testing.T) {
	const body = "Qoder queued the request for efficient (this plan's queue: p3)"
	s := &Server{}
	t.Run("named stream status and one active account", func(t *testing.T) {
		c := queueSeat(t)
		one := 1
		c.p.MaxAccounts = &one
		h := http.Header{}
		h.Set(namedStatusHeader, "503")
		if r := s.restAfterMarked(c, 502, h, []byte(body), false); r.Key != c.restID() || r.Status != 503 || r.By != "backoff" {
			t.Fatalf("model queue: %+v", r)
		}
	})
	t.Run("spent subscription", func(t *testing.T) {
		c := queueSeat(t)
		allowances = func(string) map[string]provider.Allowance {
			return map[string]provider.Allowance{c.p.Account.User: {{Used: 100, Resets: time.Now().Add(time.Hour), Span: 7 * 24 * time.Hour}}}
		}
		if r := s.restAfterMarked(c, 503, nil, []byte(body), false); r.Key != c.restKey() || r.By != "window" {
			t.Fatalf("spent window: %+v", r)
		}
	})
	t.Run("rate limit", func(t *testing.T) {
		c := queueSeat(t)
		if r := s.restAfterMarked(c, 429, nil, []byte(body), false); r.Why != failRate {
			t.Fatalf("429: %+v", r)
		}
	})
	t.Run("overload", func(t *testing.T) {
		c := queueSeat(t)
		if r := s.restAfterMarked(c, 529, nil, []byte(body), false); r.By != "overloaded" {
			t.Fatalf("529: %+v", r)
		}
	})
	t.Run("rest disabled", func(t *testing.T) {
		c := queueSeat(t)
		c.p.RestCap = provider.RestCapOff
		if r := s.restAfterMarked(c, 503, nil, []byte(body), false); r.By != "off" {
			t.Fatalf("rest disabled: %+v", r)
		}
	})
}

// Identical replies on a provider that answered recently normally point
// to a bad request. Two queues are still two queues.
func TestQueuedModelOnTwoMates(t *testing.T) {
	codexSignedIn(t, "b@example.com", "c@example.com")
	if err := provider.SetRouting("codex", provider.Ordered); err != nil {
		t.Fatal(err)
	}
	var tried []string
	chatgptRefusing(t, &tried, func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(503)
		io.WriteString(w, `{"error":{"message":"Relay queued the request for gpt-5.5 (this plan's queue: p3)"}}`)
	}, "acct-2")
	s := New()
	routed.Lock()
	routed.answered["codex"] = time.Now()
	routed.Unlock()
	if code, _ := codexAskOn(s, `{"model":"gpt-5.5","stream":true,"input":"ping"}`); code != 200 || strings.Join(tried, ",") != "acct-1,acct-2,acct-3" {
		t.Fatalf("status %d, tried %v", code, tried)
	}
	for _, id := range []string{"codex@me@example.com", "codex@b@example.com"} {
		if _, ok := restOf(id); ok {
			t.Fatalf("whole account %s resting", id)
		}
		if _, ok := restOf(id + "/gpt-5.5"); !ok {
			t.Fatalf("%s lost its model rest", id)
		}
	}
}

// Match the id sent to the vendor, keep the rest under its local name,
// and actually ask the sibling on the same key.
func TestQueuedModelFallback(t *testing.T) {
	fresh(t)
	up := &limitedModels{refuse: limitReply(503, "Retry-After: 30", `{"error":{"message":"Relay queued the request for efficient (this plan's queue: p3)"}}`)}
	up.limit("efficient")
	srv := httptest.NewServer(up)
	t.Cleanup(srv.Close)
	p := provider.Provider{ID: "mine", Name: "Mine", Chat: srv.URL + "/v1", Models: []string{"efficient", "other"}, Key: "k-one"}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	if _, _, err := provider.SetModelID("mine/efficient", "local-model"); err != nil {
		t.Fatal(err)
	}
	if err := provider.SaveGroup(provider.Group{Name: "Chain", Routing: provider.Ordered, Members: []string{"mine/local-model", "mine/other"}}); err != nil {
		t.Fatal(err)
	}
	saved, err := provider.Find("mine")
	if err != nil {
		t.Fatal(err)
	}
	key := saved.RestKey(saved.KeyList()[0])
	h := New().Handler()
	for _, want := range []string{"efficient,other", "other"} {
		rec := askGroup(h, "", "/v1/chat/completions", `{"model":"group/chain","messages":[{"role":"user","content":"hi"}]}`)
		if got := strings.Join(up.asked(), ","); rec.Code != 200 || got != want {
			t.Fatalf("status %d, asked %q, want 200 and %q", rec.Code, got, want)
		}
		if _, ok := restOf(key); ok {
			t.Fatal("key rested")
		}
		if _, ok := restOf(key + "/local-model"); !ok {
			t.Fatal("missing rest for local-model")
		}
	}
}
