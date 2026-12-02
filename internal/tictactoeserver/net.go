package tictactoeserver

import (
	"net"
)

type player struct {
	c net.Conn
}

func PlayGame(p1, p2 net.Conn) {
}
