package tictactoeserver

import (
	"net"
	"testing"
)

func TestPlayerHasANetConnMember(t *testing.T) {
	var p altPlayer
	var c net.Conn

	c = p.Conn
	_, _ = p, c
}

func TestNewPlayerReturnsNonNil(t *testing.T) {
	p := newPlayer(nil)
	if p == nil {
		t.Errorf("newPlayer(nil) = nil, want non-nil")
	}
}
