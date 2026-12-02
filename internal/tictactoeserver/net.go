package tictactoeserver

import (
	"net"
)

type player struct {
	c net.Conn
}
