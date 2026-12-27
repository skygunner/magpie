package routes

import (
	"slices"
	"testing"
	"time"
)

func TestRecentSlowExpiringPriority(t *testing.T) {
	at := time.Date(2026, 12, 27, 1, 0, 0, 0, time.UTC)
	ss := []Seat{
		{Free: true, Lost: at, RecentSlow: true},
		{FreePlan: true, Lapse: at.Add(20 * time.Minute)},
		{Free: true, Lost: at.Add(time.Hour)},
		{Free: true, Spent: true},
		{LeftIn: "wallet", Left: 5, RecentSlow: true},
		{LeftIn: "wallet", Left: 1},
		{RecentSlow: true}, {},
	}
	if got := FreeExpiring.Order("", ss); !slices.Equal(got, []int{1, 0, 2, 4, 5, 7, 6, 3}) {
		t.Errorf("expiry, free quota or wallet order: %v", got)
	}
	if got := FreeCheapest.Order("", ss); !slices.Equal(got[:3], []int{0, 1, 2}) {
		t.Errorf("unrelated strategy moved: %v", got)
	}
	for i := range ss {
		ss[i].RecentSlow = false
	}
	if got := FreeExpiring.Order("", ss); !slices.Equal(got, []int{0, 1, 2, 4, 5, 6, 7, 3}) {
		t.Errorf("original order: %v", got)
	}
}

func TestRecentSlowFastPriority(t *testing.T) {
	ss := []Seat{{TTFT: 100, RecentSlow: true}, {TTFT: 107}, {TTFT: 112}, {Resting: true}, {Known: true, Used: 100}, {RecentSlow: true}, {}}
	if got := Fastest.Order(Peek("band"), ss); !slices.Equal(got, []int{1, 0, 2, 6, 5, 3, 4}) {
		t.Errorf("speed, untimed or spent order: %v", got)
	}
	// With no measurements the demoted first member must still get a probe.
	pool := t.Name() + time.Now().String()
	for n := 1; n <= ProbeEvery; n++ {
		got := Fastest.Order(pool, ss[5:])
		counted, probed := Probing(ss[5:], got)
		if !counted || probed != (n == ProbeEvery) || (got[0] == 0) != probed {
			t.Fatalf("request %d: %v counted %v probe %v", n, got, counted, probed)
		}
	}
}

func TestHandoffPeers(t *testing.T) {
	if !HandoffPeers(Seat{}, Seat{}) {
		t.Fatal("plain tie")
	}
	for _, s := range []Seat{{Resting: true}, {Spent: true}, {Used: 100}, {Free: true}, {Lead: true}, {RecentSlow: true}, {Learns: true}, {LeftIn: "wallet", Left: 1}, {Lost: time.Now()}, {Soon: []time.Time{time.Now()}}, {TTFT: 100}} {
		if HandoffPeers(Seat{}, s) || HandoffPeers(s, Seat{}) {
			t.Errorf("false tie: %+v", s)
		}
	}
}
