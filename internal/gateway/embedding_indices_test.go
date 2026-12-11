package gateway

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// An embeddings vendor that serializes index omitempty (Google's
// OpenAI-compat shape) drops index 0, and clients that sort data by index
// crash on the absent field. magpie fills only absent and null indices
// with the item's position, on both URL aliases; an index that is there
// and every other field are kept as the vendor said them (#3302).
func TestEmbeddingsSupplyMissingIndices(t *testing.T) {
	s, l := shelved(t)
	for _, size := range []int{2, 64} {
		t.Run(fmt.Sprintf("batch-%d", size), func(t *testing.T) {
			items := []string{`{"object":"embedding","embedding":[1.5,-2.5]}`}
			for i := 1; i < size; i++ {
				items = append(items, fmt.Sprintf(`{"object":"embedding","index":%d,"embedding":[0.3,0.4]}`, i))
			}
			l.replyToEmbeddings(`{"object":"list","data":[` + strings.Join(items, ",") + `],"model":"embed-1","usage":{"prompt_tokens":5,"total_tokens":5}}`)
			inputs := `["hello","world"` + strings.Repeat(`,"hello"`, size-2) + `]`
			code, raw := postRetrieval(t, s, "/v1/embeddings", `{"model":"embed-1","input":`+inputs+`}`)
			if code != 200 {
				t.Fatalf("%d %s", code, raw)
			}
			var answer struct {
				Data []struct {
					Index *int `json:"index"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(raw), &answer); err != nil || len(answer.Data) != size {
				t.Fatalf("embedding batch had %d items, want %d (JSON error: %v)", len(answer.Data), size, err)
			}
			for i, entry := range answer.Data {
				if entry.Index == nil {
					t.Fatalf("missing index at position %d", i)
				}
				if *entry.Index != i {
					t.Fatalf("index at position %d is %d", i, *entry.Index)
				}
			}
			if !strings.Contains(raw, `"embedding":[1.5,-2.5]`) || !strings.Contains(raw, `"prompt_tokens":5`) {
				t.Fatalf("vector or usage changed: %s", raw)
			}
		})
	}
	l.replyToEmbeddings(`{"object":"list","data":[{"object":"embedding","index":null,"embedding":[9.9]}]}`)
	code, raw := postRetrieval(t, s, "/embeddings", `{"model":"embed-1","input":"hi"}`)
	if code != 200 || !strings.Contains(raw, `"index":0`) || strings.Contains(raw, "null") {
		t.Fatalf("bare alias, null index: %d %s", code, raw)
	}
	l.replyToEmbeddings(`{"object":"list","data":[{"object":"embedding","index":7,"embedding":[0.1]},{"object":"embedding","index":0,"embedding":[0.2]}]}`)
	_, raw = postRetrieval(t, s, "/v1/embeddings", `{"model":"embed-1","input":"hi"}`)
	if !strings.Contains(raw, `"index":7`) || !strings.Contains(raw, `"index":0`) {
		t.Fatalf("explicit indices were touched: %s", raw)
	}
}

// A rerank reply, a complete embeddings answer and anything that isn't an
// embeddings list go to the client as the vendor said them.
func TestEmbeddingIndicesPreserveOtherAnswers(t *testing.T) {
	s, l := shelved(t)
	_, raw := postRetrieval(t, s, "/v1/rerank", `{"model":"rerank-1","query":"q","documents":["a","b"]}`)
	if !strings.Contains(raw, `"relevance_score":0.9`) {
		t.Fatalf("rerank reply changed: %s", raw)
	}
	complete := `{"object":"list", "data":[{"object":"embedding","index":0,"embedding":[1.1]},{"object":"embedding","index":1,"embedding":[2.2]}]}`
	l.replyToEmbeddings(complete)
	_, raw = postRetrieval(t, s, "/v1/embeddings", `{"model":"embed-1","input":"hi"}`)
	if raw != complete {
		t.Fatalf("a complete answer changed: %s", raw)
	}
	const malformed = `not json at all`
	l.replyToEmbeddings(malformed)
	_, raw = postRetrieval(t, s, "/v1/embeddings", `{"model":"embed-1","input":"hi"}`)
	if raw != malformed {
		t.Fatalf("a malformed answer changed: %s", raw)
	}
	l.replyToEmbeddings("")
	if code, raw := postRetrieval(t, s, "/v1/embeddings", `{"model":"lib/chat-model","input":"hi"}`); code != 400 || !strings.Contains(raw, "not an embedding model") {
		t.Fatalf("error pass-through changed: %d %s", code, raw)
	}
}
