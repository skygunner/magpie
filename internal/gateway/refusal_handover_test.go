package gateway

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"

	"github.com/yetone/magpie/internal/provider"
)

// GLM on a Chat API reasoning, its filter then ending the reply with
// nothing said: Zhipu's finish_reason "sensitive" (yhwangl on X: the
// thinking was shown, the answer never came, and the next model wasn't
// asked).
var glmThoughtThenSensitive = sse(
	`data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"first thought"}}]}`,
	`data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_content":" second thought"}}]}`,
	`data: {"id":"c1","choices":[{"index":0,"delta":{},"finish_reason":"sensitive"}],"usage":{"prompt_tokens":3,"completion_tokens":5,"total_tokens":8}}`,
	`data: [DONE]`)

// The same, ended by OpenAI's content_filter.
var chatThoughtThenFiltered = strings.Replace(glmThoughtThenSensitive, `"sensitive"`, `"content_filter"`, 1)

// The same, ended by Zhipu's 1301 error mid-stream.
var glmThoughtThen1301 = sse(
	`data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"first thought"}}]}`,
	`data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_content":" second thought"}}]}`,
	`data: {"error":{"code":"1301","message":"系统检测到输入或生成内容可能包含不安全或敏感内容，请您避免输入易产生敏感内容的提示语，感谢您的配合。"}}`)

// An Anthropic API's reasoning, its thinking block still open when the
// filter's stop_reason "refusal" ends it.
var glmAnthropicThoughtThenRefused = sse(
	`event: message_start`+"\n"+`data: {"type":"message_start","message":{"id":"m1","role":"assistant","model":"glm-5.1","content":[],"usage":{"input_tokens":3}}}`,
	`event: content_block_start`+"\n"+`data: {"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
	`event: content_block_delta`+"\n"+`data: {"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"first thought"}}`,
	`event: content_block_delta`+"\n"+`data: {"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":" second thought"}}`,
	`event: message_delta`+"\n"+`data: {"type":"message_delta","delta":{"stop_reason":"refusal","stop_sequence":null},"usage":{"output_tokens":5}}`,
	`event: message_stop`+"\n"+`data: {"type":"message_stop"}`)

const chatStreamAsk = `{"model":"group/g","stream":true,"messages":[{"role":"user","content":"hi"}]}`

// dataOf reads an SSE body's data, one per event, [DONE] as it is.
func dataOf(t *testing.T, body string) []string {
	t.Helper()
	var out []string
	sc := bufio.NewScanner(strings.NewReader(body))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if d, ok := strings.CutPrefix(sc.Text(), "data:"); ok {
			out = append(out, strings.TrimSpace(d))
		}
	}
	return out
}

// A group's first member that reasons as it comes (a vendor whose filter
// isn't known to refuse after reasoning, GLM's way) and is refused by its
// filter before a word of its answer is said hands the request to the
// next member, whose answer follows the reasoning in the same stream, as
// one reply: Claude Code's, Codex's and a Chat client's. Nobody rests for
// it. Before, the agent had the reasoning, then the refusal, and the next
// member was never asked (yhwangl on X).
func TestRefusalAfterShownThinkingGoesToTheNext(t *testing.T) {
	for _, up := range []struct {
		name  string
		proto provider.Protocol
		body  string
	}{
		{"chat sensitive", provider.Chat, glmThoughtThenSensitive},
		{"chat content_filter", provider.Chat, chatThoughtThenFiltered},
		{"chat 1301", provider.Chat, glmThoughtThen1301},
		{"anthropic refusal", provider.Anthropic, glmAnthropicThoughtThenRefused},
	} {
		for _, client := range []struct {
			name, path, ask string
			check           func(t *testing.T, body string)
		}{
			{"messages", "/v1/messages", claudeCodeAsk, checkAnthropicSpliced},
			{"chat", "/v1/chat/completions", chatStreamAsk, checkChatSpliced},
			{"responses", "/v1/responses", codexAsk, checkResponsesSpliced},
		} {
			t.Run(up.name+" to "+client.name, func(t *testing.T) {
				fresh(t)
				a := &scripted{replies: []reply{{200, "text/event-stream", up.body}}}
				b := &scripted{replies: []reply{{200, "text/event-stream", anthropicAnswer}}}
				scriptedOn(t, "a", up.proto, a)
				scriptedOn(t, "b", provider.Anthropic, b)
				refusalGroup(t, "a/m", "b/m")
				s := New()
				code, body := sendTo(s, client.path, client.ask)
				if code != 200 || a.n != 1 || b.n != 1 {
					t.Fatalf("%d (a %d, b %d): %s", code, a.n, b.n, body)
				}
				if !strings.Contains(body, "first thought") || !strings.Contains(body, " second thought") || !strings.Contains(body, "from b") {
					t.Fatalf("not the reasoning and then the next member's answer: %s", body)
				}
				said := withoutMinted(body)
				for _, w := range []string{"sensitive", "content_filter", "refusal", "1301", "safety filter"} {
					if strings.Contains(said, w) {
						t.Fatalf("the refusal (%s) reached the agent: %s", w, body)
					}
				}
				client.check(t, body)
				r := lastRoute(s)
				if len(r.Tries) != 2 || r.Tries[0].Fail != failRefused || r.Tries[0].Rest != nil || r.Tries[1].Fail != "" {
					t.Fatalf("tries: %+v", r.Tries)
				}
				if s.resting("a") {
					t.Fatal("the refused member was set aside")
				}
			})
		}
	}
}

// One message, the reasoning's block stopped before the next member's
// text block, numbered after it.
func checkAnthropicSpliced(t *testing.T, body string) {
	t.Helper()
	starts, blocks, open := 0, 0, map[int64]bool{}
	for _, d := range dataOf(t, body) {
		switch gjson.Get(d, "type").String() {
		case "message_start":
			starts++
		case "content_block_start":
			i := gjson.Get(d, "index").Int()
			if i != int64(blocks) || len(open) > 0 {
				t.Fatalf("block %d begun as block %d, %v still open: %s", blocks, i, open, body)
			}
			blocks++
			open[i] = true
		case "content_block_delta":
			if !open[gjson.Get(d, "index").Int()] {
				t.Fatalf("a delta for a block not open: %s", d)
			}
		case "content_block_stop":
			delete(open, gjson.Get(d, "index").Int())
		}
	}
	if starts != 1 || blocks != 2 || len(open) != 0 || strings.Count(body, `"type":"message_stop"`) != 1 {
		t.Fatalf("message_start %d, blocks %d, open %v: %s", starts, blocks, open, body)
	}
}

// One stream, one [DONE].
func checkChatSpliced(t *testing.T, body string) {
	t.Helper()
	ev := dataOf(t, body)
	if strings.Count(body, "[DONE]") != 1 || ev[len(ev)-1] != "[DONE]" {
		t.Fatalf("not one stream: %s", body)
	}
	for _, d := range ev[:len(ev)-1] {
		if !json.Valid([]byte(d)) {
			t.Fatalf("a chunk that isn't JSON: %q", d)
		}
	}
}

// One response begun, the next member's message after the reasoning's
// item, the sequence numbers going on from the reasoning's.
func checkResponsesSpliced(t *testing.T, body string) {
	t.Helper()
	created, last, items := 0, int64(-1), map[string]int64{}
	for _, d := range dataOf(t, body) {
		typ := gjson.Get(d, "type").String()
		if typ == "response.created" {
			created++
		}
		if sq := gjson.Get(d, "sequence_number"); sq.Exists() {
			if sq.Int() != last+1 {
				t.Fatalf("sequence_number %d after %d: %s", sq.Int(), last, body)
			}
			last = sq.Int()
		}
		if typ == "response.output_item.added" {
			items[gjson.Get(d, "item.type").String()] = gjson.Get(d, "output_index").Int()
		}
	}
	if created != 1 || strings.Count(body, `"type":"response.completed"`) != 1 {
		t.Fatalf("response.created %d: %s", created, body)
	}
	if r, ok := items["reasoning"]; !ok || items["message"] != r+1 {
		t.Fatalf("output items %v: %s", items, body)
	}
}

// With nobody behind it, the refusal after shown reasoning is the
// agent's, as before.
func TestRefusalAfterShownThinkingWithNoOneElse(t *testing.T) {
	fresh(t)
	a := &scripted{replies: []reply{{200, "text/event-stream", glmThoughtThenSensitive}}}
	scriptedOn(t, "a", provider.Chat, a)
	refusalGroup(t, "a/m")
	s := New()
	code, body := sendTo(s, "/v1/chat/completions", chatStreamAsk)
	if code != 200 || a.n != 1 || !strings.Contains(body, "first thought") || !strings.Contains(body, `"finish_reason":"sensitive"`) {
		t.Fatalf("%d (a %d): %s", code, a.n, body)
	}
	if r := lastRoute(s); len(r.Tries) != 1 || r.Tries[0].Rest != nil {
		t.Fatalf("tries: %+v", r.Tries)
	}
}

// A vendor's finish code for its filter once the answer's text began is
// still its word that the turn was never answered (#5075): the next
// member answers in the same stream, what went out first staying as the
// reasoning of a handed-over try does. Before, the reply ended on the
// vendor's finish code, and a client that reads finish reasons failed
// the whole turn on it.
func TestRefusalAfterThinkingAndTextFailsOver(t *testing.T) {
	fresh(t)
	late := sse(
		`data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"first thought"}}]}`,
		`data: {"id":"c1","choices":[{"index":0,"delta":{"content":"half"}}]}`,
		`data: {"id":"c1","choices":[{"index":0,"delta":{},"finish_reason":"sensitive"}]}`,
		`data: [DONE]`)
	a := &scripted{replies: []reply{{200, "text/event-stream", late}}}
	b := &scripted{replies: []reply{{200, "text/event-stream", anthropicAnswer}}}
	scriptedOn(t, "a", provider.Chat, a)
	scriptedOn(t, "b", provider.Anthropic, b)
	refusalGroup(t, "a/m", "b/m")
	s := New()
	code, body := sendTo(s, "/v1/chat/completions", chatStreamAsk)
	if code != 200 || a.n != 1 || b.n != 1 || !strings.Contains(body, "first thought") || !strings.Contains(body, "half") || !strings.Contains(body, "from b") || strings.Contains(body, "sensitive") {
		t.Fatalf("%d (a %d, b %d): %s", code, a.n, b.n, body)
	}
	checkChatSpliced(t, body)
	if r := lastRoute(s); len(r.Tries) != 2 || r.Tries[0].Fail != failRefused || r.Tries[0].Rest != nil {
		t.Fatalf("tries: %+v", r.Tries)
	}
	if s.resting("a") {
		t.Fatal("the member that answered before its filter's code was set aside")
	}
}

// Two members in a row refused after their reasoning: the third answers,
// its block numbered after both.
func TestRefusalHandedOverTwice(t *testing.T) {
	fresh(t)
	a := &scripted{replies: []reply{{200, "text/event-stream", glmAnthropicThoughtThenRefused}}}
	b := &scripted{replies: []reply{{200, "text/event-stream", glmAnthropicThoughtThenRefused}}}
	c := &scripted{replies: []reply{{200, "text/event-stream", anthropicAnswer}}}
	scriptedOn(t, "a", provider.Anthropic, a)
	scriptedOn(t, "b", provider.Anthropic, b)
	scriptedOn(t, "c", provider.Anthropic, c)
	refusalGroup(t, "a/m", "b/m", "c/m")
	s := New()
	code, body := sendTo(s, "/v1/messages", claudeCodeAsk)
	if code != 200 || a.n != 1 || b.n != 1 || c.n != 1 || !strings.Contains(body, "from b") || strings.Contains(body, "refusal") {
		t.Fatalf("%d (a %d, b %d, c %d): %s", code, a.n, b.n, c.n, body)
	}
	if strings.Count(body, `"type":"message_start"`) != 1 || !strings.Contains(body, `{"type":"content_block_start","index":2,"content_block":{"type":"text"`) {
		t.Fatalf("not one message of three blocks: %s", body)
	}
}

// The vendors' words for their filter refusing, beside OpenAI's and
// Anthropic's: Zhipu's, DashScope's and Volcengine Ark's.
func TestSensitiveContentRefusals(t *testing.T) {
	for _, raw := range []string{
		`{"error":{"code":"1301","message":"系统检测到输入或生成内容可能包含不安全或敏感内容"}}`,
		`{"error":{"code":"data_inspection_failed","type":"data_inspection_failed","message":"Input data may contain inappropriate content."}}`,
		`{"code":"DataInspectionFailed","message":"Output data may contain inappropriate content."}`,
		`{"error":{"code":"OutputTextSensitiveContentDetected","message":"The request failed because the output text may contain sensitive information."}}`,
		`{"error":{"code":"InputTextSensitiveContentDetected","message":"x"}}`,
	} {
		if _, ok := policyRefusal([]byte(raw)); !ok {
			t.Errorf("not a refusal: %s", raw)
		}
	}
	for _, raw := range []string{
		`{"error":{"code":"1301","message":"rate limited"}}`,
		`{"error":{"code":"1113","message":"余额不足"}}`,
	} {
		if _, ok := policyRefusal([]byte(raw)); ok {
			t.Errorf("a refusal: %s", raw)
		}
	}
	if stopFromChat("sensitive") != "filter" {
		t.Error("Zhipu's sensitive is not the filter's stop")
	}
}

// A group's Claude, GPT or Gemini member trusted with its reasoning
// (holdsThinking, #4166) lets it through as it comes, and what ends the
// try before a word of the answer still goes to the next member, as it
// did while the reasoning was held (#248): a refusal and a retryable
// error alike, whose answer follows the reasoning in the same stream, as
// one reply, for Claude Code, Codex and a Chat client. An error the next
// member wouldn't answer otherwise (a request at fault) is the agent's.
func TestTrustedThinkingFailsOverOnEveryPath(t *testing.T) {
	chatAnswered := sse(
		`data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"hm"}}]}`,
		`data: {"id":"c1","choices":[{"index":0,"delta":{"content":"from a"}}]}`,
		`data: {"id":"c1","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":5,"total_tokens":8}}`,
		`data: [DONE]`)
	chatThought := strings.Join(strings.SplitAfter(glmThoughtThenSensitive, "\n\n")[:2], "")
	anthropicThought := strings.Join(strings.SplitAfter(glmAnthropicThoughtThenRefused, "\n\n")[:4], "")
	anthropicError := func(typ, msg string) string {
		return anthropicThought + sse(`event: error`+"\n"+`data: {"type":"error","error":{"type":"`+typ+`","message":"`+msg+`"}}`)
	}
	for _, up := range []struct {
		name, model string
		proto       provider.Protocol
		answered    string
		refused     string
		overloaded  string
		invalid     string
	}{
		{"claude", "claude-opus-5-5", provider.Anthropic, anthropicThoughtThenAnswered, glmAnthropicThoughtThenRefused,
			anthropicError("overloaded_error", "Overloaded"), anthropicError("invalid_request_error", "invalid tool schema")},
		{"gpt", "gpt-5.5", provider.Chat, chatAnswered, chatThoughtThenFiltered,
			chatThought + sse(`data: {"error":{"message":"Overloaded","type":"server_error"}}`),
			chatThought + sse(`data: {"error":{"message":"invalid tool schema","type":"invalid_request_error"}}`)},
		{"gemini", "gemini-3-pro", provider.Chat, chatAnswered, chatThoughtThenFiltered,
			chatThought + sse(`data: {"error":{"message":"Overloaded","type":"server_error"}}`),
			chatThought + sse(`data: {"error":{"message":"invalid tool schema","type":"invalid_request_error"}}`)},
	} {
		for _, end := range []string{"refused", "overloaded", "invalid"} {
			for _, client := range []struct {
				name, path, ask string
				check           func(t *testing.T, body string)
			}{
				{"messages", "/v1/messages", claudeCodeAsk, checkAnthropicSpliced},
				{"chat", "/v1/chat/completions", chatStreamAsk, checkChatSpliced},
				{"responses", "/v1/responses", codexAsk, checkResponsesSpliced},
			} {
				t.Run(up.name+" "+end+" to "+client.name, func(t *testing.T) {
					fresh(t)
					last := map[string]string{"refused": up.refused, "overloaded": up.overloaded, "invalid": up.invalid}[end]
					a := &scripted{replies: []reply{
						{200, "text/event-stream", up.answered},
						{200, "text/event-stream", up.answered},
						{200, "text/event-stream", up.answered},
						{200, "text/event-stream", last},
					}}
					scriptedOn(t, "a", up.proto, a)
					pa, err := provider.Find("a")
					if err != nil {
						t.Fatal(err)
					}
					pa.Models = []string{up.model}
					if err := provider.Save(*pa); err != nil {
						t.Fatal(err)
					}
					b := &scripted{replies: []reply{{200, "text/event-stream", anthropicAnswer}}}
					scriptedOn(t, "b", provider.Anthropic, b)
					refusalGroup(t, "a/"+up.model, "b/m")
					s := New()
					for i := range thoughtCleanMost {
						if code, body := sendTo(s, client.path, client.ask); code != 200 || !strings.Contains(body, "from a") {
							t.Fatalf("warm-up %d: %d %s (a %d)", i+1, code, body, a.n)
						}
					}
					code, body := sendTo(s, client.path, client.ask)
					// trusted: the reasoning went through as it came
					if code != 200 || a.n != thoughtCleanMost+1 || !strings.Contains(body, "first thought") {
						t.Fatalf("%d (a %d, b %d): %s", code, a.n, b.n, body)
					}
					r := lastRoute(s)
					if end == "invalid" {
						if b.n != 0 || !strings.Contains(body, "invalid tool schema") || len(r.Tries) != 1 {
							t.Fatalf("a request at fault isn't the agent's (b %d): %s %+v", b.n, body, r.Tries)
						}
						return
					}
					if b.n != 1 || !strings.Contains(body, "from b") {
						t.Fatalf("the next member didn't answer (b %d): %s", b.n, body)
					}
					for _, w := range []string{"content_filter", `"refusal"`, "Overloaded", "overloaded"} {
						if strings.Contains(body, w) {
							t.Fatalf("the failure (%s) reached the agent: %s", w, body)
						}
					}
					client.check(t, body)
					if len(r.Tries) != 2 || r.Tries[1].Fail != "" {
						t.Fatalf("tries: %+v", r.Tries)
					}
					if end == "refused" && (r.Tries[0].Fail != failRefused || r.Tries[0].Rest != nil) {
						t.Fatalf("refused try: %+v", r.Tries[0])
					}
					if end == "overloaded" && r.Tries[0].Status != 529 {
						t.Fatalf("overloaded try: %+v", r.Tries[0])
					}
				})
			}
		}
	}
}

func TestEmptyReplyAfterThinkingDoesNotReplay(t *testing.T) {
	for name, thought := range map[string]string{
		"reasoning": `data: {"id":"first","model":"first-model","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"first thought"}}]}`,
		"ping":      `data: {"id":"first","model":"first-model","choices":[{"index":0,"delta":{"role":"assistant"}}]}`,
		// an empty thinking delta is framing, not reasoning said: the handover
		// stays, as it did while the reasoning was held
		"empty thinking": `data: {"id":"first","model":"first-model","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":""}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			fresh(t)
			sent := make(chan struct{})
			clientHasIt := make(chan struct{})
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.ReadAll(r.Body)
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w, thought+"\n\n")
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				close(clientHasIt)
				<-sent
				io.WriteString(w, `data: {"id":"first","model":"first-model","choices":[{"index":0,"delta":{},"finish_reason":"length"}],"usage":{"prompt_tokens":10,"completion_tokens":8192,"completion_tokens_details":{"reasoning_tokens":8192}}}`+"\n\n")
				io.WriteString(w, "data: [DONE]\n\n")
			}))
			t.Cleanup(up.Close)
			go func() {
				<-clientHasIt
				time.Sleep(200 * time.Millisecond)
				close(sent)
			}()
			if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Models: []string{"m"}, Chat: up.URL + "/v1"}); err != nil {
				t.Fatal(err)
			}
			b := &scripted{replies: []reply{{200, "text/event-stream", chatFromB}}}
			scriptedOn(t, "b", provider.Chat, b)
			refusalGroup(t, "a/m", "b/m")
			ask := `{"model":"group/g","stream":true,"max_tokens":8192,"messages":[{"role":"user","content":"hi"}]}`
			code, body := sendTo(New(), "/v1/chat/completions", ask)
			if name == "ping" || name == "empty thinking" {
				// a lead event, or a thinking delta with nothing in it, is no
				// reply begun: the next member answers, its stream following
				// in the same response
				if code != 200 || b.n != 1 || !strings.Contains(body, "from b") {
					t.Fatalf("%d (b %d): %s", code, b.n, body)
				}
				return
			}
			// the reasoning reached the client in the protocol's own shape:
			// the reply is begun, and the empty reply after it ends it
			if code != 200 || b.n != 0 || !strings.Contains(body, "first thought") || !strings.Contains(body, emptyReply) {
				t.Fatalf("%d (b %d): %s", code, b.n, body)
			}
		})
	}
}

func TestThinkingSaidReasoningItems(t *testing.T) {
	for _, field := range []string{"summary", "content"} {
		for _, text := range []string{"", "first thought"} {
			ev := []byte(`data: {"type":"response.output_item.added","item":{"type":"reasoning","` + field + `":[{"type":"summary_text","text":"` + text + `"}]}}` + "\n\n")
			if got := thinkingSaid(ev); got != (text != "") {
				t.Errorf("%s text %q: got %v", field, text, got)
			}
		}
	}
}

// A Responses client sees a reasoning item before the upstream error. Its
// summary or content is part of the reply and must not be followed by a
// second member's answer in the same stream.
func TestResponsesReasoningItemEmptyReplyDoesNotFailOver(t *testing.T) {
	for _, field := range []string{"summary"} {
		t.Run(field, func(t *testing.T) {
			fresh(t)
			proceed := make(chan struct{})
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w, `event: response.output_item.added`+"\n"+`data: {"type":"response.output_item.added","output_index":0,"item":{"id":"rs_first","type":"reasoning","`+field+`":[{"type":"summary_text","text":"first thought"}]}}`+"\n\n")
				w.(http.Flusher).Flush()
				select {
				case <-proceed:
				case <-r.Context().Done():
					return
				}
				io.WriteString(w, `event: error`+"\n"+`data: {"type":"error","error":{"message":"an empty reply (the model answered nothing; try again)","code":502}}`+"\n\n")
			}))
			t.Cleanup(up.Close)
			if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Models: []string{"m"}, Responses: up.URL + "/v1"}); err != nil {
				t.Fatal(err)
			}
			b := &scripted{replies: []reply{{200, "text/event-stream", anthropicAnswer}}}
			scriptedOn(t, "b", provider.Anthropic, b)
			refusalGroup(t, "a/m", "b/m")
			gw := httptest.NewServer(New().Handler())
			t.Cleanup(gw.Close)
			client := &http.Client{Timeout: 10 * time.Second}
			resp, err := client.Post(gw.URL+"/v1/responses", "application/json", strings.NewReader(codexAsk))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			rd := bufio.NewReader(resp.Body)
			var first strings.Builder
			for !strings.Contains(first.String(), "first thought") {
				line, err := rd.ReadString('\n')
				first.WriteString(line)
				if err != nil {
					t.Fatalf("reasoning not received: %v %s", err, first.String())
				}
			}
			close(proceed)
			rest, err := io.ReadAll(rd)
			if err != nil || b.n != 0 || !strings.Contains(string(rest), emptyReply) {
				t.Fatalf("status %d, b %d, err %v, stream %s%s", resp.StatusCode, b.n, err, first.String(), rest)
			}
		})
	}
}

// minted is a value the gateway makes up for a reply: its ids and its
// times. A random id or a Unix second can spell a refusal's code
// ("created":1795713014 has 1301 in it, #5761).
var minted = regexp.MustCompile(`"(id|[a-z_]*_id|created|created_at)":\s*("[^"]*"|\d+)`)

// withoutMinted is a reply with every minted value blanked, for a check
// that a word the upstream said is gone from it.
func withoutMinted(body string) string { return minted.ReplaceAllString(body, `"$1":_`) }

// The check looks past what the gateway mints and still sees a refusal:
// a time or an id that spells 1301 is blanked, the upstream's code and
// words are not (#5761).
func TestWithoutMintedKeepsTheRefusal(t *testing.T) {
	minted := `data: {"id":"msg_9a1301f","created":1795713014,"response":{"created_at":1795713014,"item_id":"rs_1301"}}`
	if got := withoutMinted(minted); strings.Contains(got, "1301") {
		t.Errorf("a minted value kept: %s", got)
	}
	for _, said := range []string{
		`data: {"error":{"code":"1301","message":"系统检测到输入或生成内容可能包含不安全或敏感内容"}}`,
		`data: {"choices":[{"finish_reason":"sensitive"}]}`,
		`{"type":"refusal","refusal":"no"}`,
	} {
		if withoutMinted(said) != said {
			t.Errorf("the upstream's words changed: %s → %s", said, withoutMinted(said))
		}
	}
}
