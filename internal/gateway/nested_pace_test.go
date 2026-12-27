package gateway

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestNestedPace(t *testing.T) {
	for _, routing := range []string{"", provider.FreeExpiring, provider.Fastest} {
		t.Run("routing="+routing, func(t *testing.T) {
			fresh(t)
			forgetSpeeds()
			t.Cleanup(forgetSpeeds)
			var stall atomic.Bool
			serveOn(t, "a", "ka", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				if stall.Load() {
					<-r.Context().Done()
					return
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, chatOK)
			}))
			serveOn(t, "b", "kb", []string{"m"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, nonStreamOK)
			}))
			for _, g := range []provider.Group{
				{Name: "inner", Members: []string{"a/m", "b/m"}, Routing: routing, NonStreamTimeout: 1},
				{Name: "general", Members: []string{"group/inner"}, Routing: provider.Ordered, Affinity: provider.AffinityOff},
				{Name: "other", Members: []string{"group/inner"}, Affinity: provider.AffinityOff},
			} {
				if err := provider.SaveGroup(g); err != nil {
					t.Fatal(err)
				}
			}
			s := New()
			ask := func(group, ms, first string) {
				t.Helper()
				w := budgetedChat(t, s, strings.Replace(nonStreamAsk, "general", group, 1), ms)
				route := lastRoute(s)
				if w.Code != 200 || len(route.Tries) == 0 || route.Tries[0].ID != first {
					t.Fatalf("%s: %d %+v", group, w.Code, route.Tries)
				}
			}
			stall.Store(true)
			ask("general", "", "a")
			noRests()
			ask("general", "4000", "a")
			noRests()
			stall.Store(false)
			ask("general", "", "b")
			if order := lastRoute(s).Order; len(order) != 2 || !order[1].RecentSlow || order[0].RecentSlow {
				t.Fatalf("order %+v", order)
			}
			ask("other", "4000", "a")
			if routing == provider.Fastest {
				// The fifth request probes the slow seat. Its prompt reply restores it.
				ask("general", "4000", "a")
				ask("general", "4000", "a")
			} else {
				ask("general", "4000", "b")
			}
		})
	}
}

func TestNestedPaceBoundaries(t *testing.T) {
	fresh(t)
	forgetSpeeds()
	t.Cleanup(forgetSpeeds)
	serveOn(t, "a", "ka", []string{"one", "two"}, &countedOK{})
	serveOn(t, "b", "kb", []string{"m"}, &countedOK{})
	for _, tc := range []struct {
		name string
		g    provider.Group
	}{
		{"ordered", provider.Group{Routing: provider.Ordered}},
		{"manual", provider.Group{Routing: provider.Manual, Pick: "a/one"}},
		{"cost", provider.Group{Routing: provider.Cheapest}},
		{"first", provider.Group{First: "member:a/one"}},
		{"rule", provider.Group{Rules: []provider.Rule{{Use: "a/one", Tokens: 1}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.g
			g.Name = tc.name
			g.Members = []string{"a/one", "a/two", "b/m"}
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			if g.First != "" {
				if err := provider.FirstInGroup(tc.name, g.First); err != nil {
					t.Fatal(err)
				}
			}
			root := provider.Group{ID: "top", Name: "Top", Members: []string{"group/" + tc.name}, Routing: provider.Ordered}
			cs, _ := planGroupFor(root, provider.MembersOf(root), provider.Chat, planned{adaptive: true, nestedPace: true})
			if len(cs) == 0 {
				t.Fatal("empty group")
			}
			for _, c := range cs {
				if c.peer != nil || c.learnPace || c.recentSlow {
					t.Errorf("unexpected preference for %s", c.model)
				}
			}
		})
	}
}
