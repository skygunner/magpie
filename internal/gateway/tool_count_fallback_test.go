package gateway

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

// kiloToolCount400 is Kilo Gateway's word for a request carrying more
// tools than it takes (#3794); fortyTwoToolCount400 is FortyTwo's, one
// that took 256 and refused 257 (#3794, comment 7549965448, Deshaun2026).
const kiloToolCount400 = `{"error":{"message":"Kilo Gateway: Invalid value for 'tools': maximum number of items is 128.","type":"invalid_request_error"}}`

const fortyTwoToolCount400 = `{"error":{"code":"invalid_request","message":"FortyTwo: 'tools' must be an array of 1 to 256 tools.","param":"tools","type":"invalid_request_error"}}`

func TestGroupFailsOverAToolCountLimit(t *testing.T) {
	for _, c := range []struct {
		name    string
		refusal string
		limit   int
		said    string
	}{
		{"kilo", kiloToolCount400, 128, "maximum number of items is 128"},
		{"fortytwo", fortyTwoToolCount400, 256, "'tools' must be an array of 1 to 256 tools"},
	} {
		for _, stream := range []bool{false, true} {
			t.Run(c.name+"/"+fmt.Sprint(stream), func(t *testing.T) {
				fresh(t)
				a := &fake{t: t, ctype: "application/json", reply: chatOK}
				a.refuse = func(body []byte) (int, string) {
					var request struct{ Tools []json.RawMessage }
					if err := json.Unmarshal(body, &request); err != nil {
						t.Error(err)
					}
					if len(request.Tools) > c.limit {
						return 400, c.refusal
					}
					return 0, ""
				}
				b := &fake{t: t, ctype: "application/json", reply: chatOK}
				if stream {
					b.ctype, b.reply = "text/event-stream", chatStreamOK
					a.ctype, a.reply = b.ctype, b.reply
				}
				twoProviders(t, a, b)
				if err := provider.SaveGroup(provider.Group{Name: "G", Members: []string{"plan/m1", "spare/m2"}, Routing: provider.Ordered}); err != nil {
					t.Fatal(err)
				}
				tools := make([]json.RawMessage, c.limit+1)
				for i := range tools {
					tools[i] = json.RawMessage(fmt.Sprintf(`{"type":"function","function":{"name":"tool_%d","parameters":{"type":"object","properties":{}}}}`, i))
				}
				request := func(n int) string {
					body, err := json.Marshal(map[string]any{"model": "group/g", "messages": []any{map[string]string{"role": "user", "content": "hi"}}, "stream": stream, "tools": tools[:n]})
					if err != nil {
						t.Fatal(err)
					}
					return string(body)
				}
				s := New()
				for i := 1; i <= 2; i++ {
					if code, body := postAs(t, s, "", request(c.limit+1)); code != 200 || a.calls != i || b.calls != i {
						t.Fatalf("request %d: %d %s (calls %d/%d)", i, code, body, a.calls, b.calls)
					}
					var sent struct{ Tools []json.RawMessage }
					if err := json.Unmarshal(b.got, &sent); err != nil || len(sent.Tools) != c.limit+1 {
						t.Fatalf("fallback lost tools: %d, %v", len(sent.Tools), err)
					}
					r := s.trace.routes[len(s.trace.routes)-1]
					if len(r.Tries) != 2 || r.Tries[0].Fail != failShape || r.Tries[0].Rest != nil {
						t.Fatalf("tries %+v", r.Tries)
					}
				}
				// within the limit the seat takes the request itself, the
				// count the vendor's own to enforce
				if code, body := postAs(t, s, "", request(c.limit)); code != 200 || a.calls != 3 || b.calls != 2 {
					t.Fatalf("within the limit: %d %s (calls %d/%d)", code, body, a.calls, b.calls)
				}
				// a group with no other member passes the refusal on
				if err := provider.SaveGroup(provider.Group{Name: "Solo", Members: []string{"plan/m1"}, Routing: provider.Ordered}); err != nil {
					t.Fatal(err)
				}
				solo := strings.Replace(request(c.limit+1), "group/g", "group/solo", 1)
				if code, body := postAs(t, s, "", solo); code != 400 || !strings.Contains(body, c.said) {
					t.Fatalf("no fallback: %d %s", code, body)
				}
			})
		}
	}
}

func TestToolCountRefusalIsNarrow(t *testing.T) {
	for _, refusal := range []string{kiloToolCount400, fortyTwoToolCount400} {
		for _, status := range []int{400, 422} {
			if !shapeRefused(status, []byte(refusal)) || !retryable(status, []byte(refusal)) {
				t.Errorf("tool count refusal at %d was terminal: %s", status, refusal)
			}
		}
	}
	for _, body := range []string{
		strings.ReplaceAll(kiloToolCount400, "'tools'", "'messages'"),
		`{"error":{"message":"tools: field required"}}`,
		`{"error":{"message":"Invalid schema for function 'x': expected an object"}}`,
		`{"error":{"message":"Invalid value for 'tools': maximum nesting depth is 10"}}`,
		`{"error":{"message":"'tools' must be an array of objects"}}`,
	} {
		if shapeRefused(400, []byte(body)) || retryable(400, []byte(body)) {
			t.Errorf("not a tool count refusal: %s", body)
		}
	}
	if shapeRefused(200, []byte(kiloToolCount400)) {
		t.Fatal("a successful response is not a refusal")
	}
}
