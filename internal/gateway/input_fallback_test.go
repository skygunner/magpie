package gateway

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

const unnamedInput400 = `{"error":{"type":"invalid_request_error","message":"Command Code Plan: The provider rejected this request (code: invalid_value, param: input)."}}`

func TestGroupUnnamedInputFallback(t *testing.T) {
	const refusal = unnamedInput400
	const turn = `"input":[{"role":"user","content":"hi"},{"type":"function_call","name":"read","call_id":"c1","arguments":"{}"},{"type":"function_call_output","call_id":"c1","output":"ok"}]`
	const tools = `,"tools":[{"type":"function","name":"read","parameters":{"type":"object"}}]`
	for _, tc := range []struct {
		name               string
		status             int
		fault, extra, pass string
		next               bool
	}{
		{"stream", 400, refusal, `,"stream":true,"store":false` + tools, "", true},
		{"whole", 422, strings.Replace(refusal, "code: invalid_value", "type: invalid_request_error", 1), tools, "", true},
		{"structured", 400, commandCodeInputValue, tools, "", true},
		{"extra detail", 400, strings.Replace(refusal, "input).", "input). Invalid tool arguments", 1), tools, "", false},
		{"plain bad input", 400, `{"error":{"message":"Invalid input","code":"invalid_value","param":"input"}}`, tools, "", false},
		{"another field", 400, strings.Replace(refusal, "param: input", "param: tools", 1), tools, "", false},
		{"specific cause", 400, strings.Replace(refusal, `"type":`, `"code":"invalid_image","type":`, 1), tools, "", false},
		{"pass", 400, refusal, tools, "400", false},
		{"stored", 400, refusal, `,"store":true`, "", false},
		{"conversation", 400, refusal, `,"conversation":"conv_1"`, "", false},
		{"continuation", 400, refusal, `,"previous_response_id":"resp_1"`, "", false},
		{"background", 400, refusal, `,"background":true`, "", false},
		{"hosted tool", 400, refusal, `,"tools":[{"type":"web_search"}]`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fresh(t)
			if tc.pass != "" {
				retryRulesSet(t, -1, "", tc.pass)
			}
			a := &scripted{replies: []reply{{tc.status, "", tc.fault}}}
			answer := reply{200, "", chatOK}
			if strings.Contains(tc.extra, `"stream":true`) {
				answer = reply{200, "text/event-stream", chatSSEReply("hello")}
			}
			b := &scripted{replies: []reply{answer}}
			scriptedOn(t, "a", provider.Responses, a)
			scriptedOn(t, "b", provider.Chat, b)
			if err := provider.SaveGroup(provider.Group{Name: "G", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered}); err != nil {
				t.Fatal(err)
			}
			s := New()
			code, body := postTo(t, s, "/v1/responses", `{"model":"group/g",`+turn+tc.extra+`}`)
			if !tc.next {
				if code != tc.status || a.n != 1 || b.n != 0 {
					t.Fatalf("status %d, calls %d/%d: %s", code, a.n, b.n, body)
				}
				return
			}
			if code != 200 || !strings.Contains(body, "hello") || a.n != 1 || b.n != 1 {
				t.Fatalf("status %d, calls %d/%d: %s", code, a.n, b.n, body)
			}
			tries := s.trace.routes[len(s.trace.routes)-1].Tries
			if len(tries) != 2 || tries[0].Status != tc.status || tries[0].Fail != failShape || tries[0].Rest != nil {
				t.Fatalf("tries: %+v", tries)
			}
		})
	}
}

func TestGroupUnnamedInputAfterOutput(t *testing.T) {
	fresh(t)
	first := &refuser{always: true, begun: true, err: unnamedInput400}
	up := httptest.NewServer(first)
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Models: []string{"m"}, Responses: up.URL}); err != nil {
		t.Fatal(err)
	}
	b := &scripted{replies: []reply{{200, "text/event-stream", chatStreamOK}}}
	scriptedOn(t, "b", provider.Chat, b)
	if err := provider.SaveGroup(provider.Group{Name: "G", Members: []string{"a/m", "b/m"}, Routing: provider.Ordered}); err != nil {
		t.Fatal(err)
	}
	_, body := postTo(t, New(), "/v1/responses", `{"model":"group/g","stream":true,"input":"hi"}`)
	if len(first.sent()) != 1 || b.n != 0 || !strings.Contains(body, "half of it") {
		t.Fatalf("second member called %d times: %s", b.n, body)
	}
}
