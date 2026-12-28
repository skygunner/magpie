package gateway

import (
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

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
				if c.learnPace || c.recentSlow {
					t.Errorf("unexpected preference for %s", c.model)
				}
			}
		})
	}
}
func TestNestedPaceIsolation(t *testing.T) {
	fresh(t)
	forgetSpeeds()
	t.Cleanup(forgetSpeeds)
	for _, p := range []string{"a", "b"} {
		serveOn(t, p, "k", []string{"m"}, &countedOK{})
	}
	if err := provider.SaveGroup(provider.Group{Name: "child", Members: []string{"a/m", "b/m"}}); err != nil {
		t.Fatal(err)
	}
	plan := func(id string, enabled bool) []candidate {
		root := provider.Group{ID: id, Name: id, Members: []string{"group/child"}, Routing: provider.Ordered}
		cs, _ := planGroupFor(root, provider.MembersOf(root), provider.Chat, planned{adaptive: enabled, nestedPace: enabled})
		if len(cs) != 2 {
			t.Fatal(len(cs))
		}
		return cs
	}
	cs := plan("root", true)
	if !cs[0].learnPace || cs[0].paceScope == "" {
		t.Fatal("missing scope")
	}
	now := time.Now()
	noteMemberPace(&cs[0], true, now)
	noteMemberPace(&cs[0], true, now)
	if plan("root", true)[0].p.ID != "b" || plan("other", true)[0].p.ID != "a" || plan("root", false)[0].p.ID != "a" {
		t.Fatal("scope or tie break")
	}
	noteMemberPace(&cs[0], false, time.Now())
	if plan("root", true)[0].p.ID != "a" {
		t.Fatal("recovery")
	}
}
