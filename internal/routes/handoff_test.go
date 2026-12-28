package routes

import (
	"testing"
	"time"
)

func TestHandoffPeers(t *testing.T) {
	if !HandoffPeers(Seat{}, Seat{}) {
		t.Fatal("plain tie")
	}
	for _, s := range []Seat{{Resting: true}, {Spent: true}, {Used: 100}, {Free: true}, {Lead: true}, {Learns: true}, {LeftIn: "wallet", Left: 1}, {Lost: time.Now()}, {Soon: []time.Time{time.Now()}}, {TTFT: 100}} {
		if HandoffPeers(Seat{}, s) || HandoffPeers(s, Seat{}) {
			t.Errorf("false tie: %+v", s)
		}
	}
}
