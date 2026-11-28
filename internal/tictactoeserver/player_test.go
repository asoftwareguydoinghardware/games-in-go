package tictactoeserver

import (
	"net"
	"testing"
)

func TestNewPlayerReturnsNonNil(t *testing.T) {
	p := newPlayer(nil)
	if p == nil {
		t.Errorf("newPlayer(nil) = nil, want non-nil")
	}
}

func TestPlayerImplementsNetConn(t *testing.T) {
	var c net.Conn

	p := newPlayer(nil)
	c = p
	_ = c
}
