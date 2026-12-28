package gateway

import (
	"github.com/yetone/magpie/internal/provider"
	"strings"
	"testing"
	"time"
)

func TestTimeoutPeerTurn(t *testing.T) {
	for _, routing := range []string{"", provider.Ordered} {
		t.Run("policy="+routing, func(t *testing.T) {
			fresh(t)
			a := &slowStart{wait: 10 * time.Second}
			b := &scripted{replies: []reply{{200, "text/event-stream", chatStreamOK}}}
			serveOn(t, "a", "ka", []string{"one", "two"}, a)
			scriptedOn(t, "b", provider.Chat, b)
			if err := provider.SaveGroup(provider.Group{Name: "G", Members: []string{"a/one", "a/two", "b/m"}, Routing: routing, FirstToken: 1}); err != nil {
				t.Fatal(err)
			}
			s := New()
			code, body := postAs(t, s, "", `{"model":"group/g","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
			want := 1
			if routing == provider.Ordered {
				want = 2
			}
			if code != 200 || !strings.Contains(body, "from b") || a.n != want || b.n != 1 {
				t.Fatalf("status %d, tries %d/%d, want %d/1", code, a.n, b.n, want)
			}
		})
	}
}
