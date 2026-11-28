package tictactoeserver

import (
	"context"
	"testing"
)

func TestNewPlayerReturnsNonNil(t *testing.T) {
	p := newPlayer(nil)
	if p == nil {
		t.Errorf("newPlayer(nil) = nil, want non-nil")
	}
}

func TestAssignPlayerSetsPlayerNumber(t *testing.T) {
	var n nullNetConn

	playerNumbers := []int{42, 23}

	for _, pn := range playerNumbers {
		p := newPlayer(n)
		p.AssignPlayerNumber(context.TODO(), pn)

		if have, want := p.playerNumber, pn; have != want {
			t.Errorf("AssignPlayerNumber(%d) made player %d, want %d", pn, have, want)
		}
	}
}
