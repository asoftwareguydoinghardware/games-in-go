package tictactoeserver

import (
	"testing"
)

func TestNewPlayerReturnsNonNil(t *testing.T) {
	p := newPlayer(nil)
	if p == nil {
		t.Errorf("newPlayer(nil) = nil, want non-nil")
	}
}
