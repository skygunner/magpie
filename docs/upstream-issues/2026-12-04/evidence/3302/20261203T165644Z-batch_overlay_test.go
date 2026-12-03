package gateway

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestIssue3302BatchSizes(t *testing.T) {
	s, l := shelved(t)
	for _, size := range []int{1, 2, 3, 5} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			inputs := make([]string, size)
			items := make([]map[string]any, size)
			for i := range inputs {
				inputs[i] = fmt.Sprintf("input %d", i)
				items[i] = map[string]any{"object": "embedding", "embedding": []float64{float64(i) + 0.125, -0.5}}
				if i != 0 {
					items[i]["index"] = i
				}
			}
			vendor, err := json.Marshal(map[string]any{"object": "list", "model": "embed-1", "data": items})
			if err != nil {
				t.Fatal(err)
			}
			l.onEmbeddings = string(vendor)
			request, err := json.Marshal(map[string]any{"model": "lib/embed-1", "input": inputs})
			if err != nil {
				t.Fatal(err)
			}
			code, response := postRetrieval(t, s, "/v1/embeddings", string(request))
			if code != 200 {
				t.Fatalf("unexpected status %d: %s", code, response)
			}
			sent := l.got("/v1/embeddings")
			var received struct {
				Input []string `json:"input"`
			}
			if len(sent) == 0 || json.Unmarshal([]byte(sent[len(sent)-1]), &received) != nil || !reflect.DeepEqual(received.Input, inputs) {
				t.Fatalf("mock did not receive inputs %v: %v", inputs, sent)
			}
			var output struct {
				Data []struct {
					Index     *int      `json:"index"`
					Embedding []float64 `json:"embedding"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(response), &output); err != nil || len(output.Data) != size {
				t.Fatalf("unexpected response: %s (%v)", response, err)
			}
			if err := os.WriteFile(filepath.Join(os.Getenv("ISSUE3302_FIXTURES"), fmt.Sprintf("%d.json", size)), []byte(response), 0600); err != nil {
				t.Fatal(err)
			}
			for i, item := range output.Data {
				if !reflect.DeepEqual(item.Embedding, items[i]["embedding"]) {
					t.Errorf("vector %d changed: %v", i, item.Embedding)
				}
				if item.Index == nil {
					t.Errorf("data[%d].index missing", i)
				} else if *item.Index != i {
					t.Errorf("data[%d].index = %d, want %d", i, *item.Index, i)
				}
			}
		})
	}
}
