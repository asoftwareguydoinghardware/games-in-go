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
