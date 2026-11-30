package tictactoeserver

import (
	"context"
	"net"
)

type altPlayer struct {
	playerNumber int
	c            net.Conn
}

func newPlayer(c net.Conn) (np *altPlayer) {
	var p altPlayer

	p.c = c

	return &p
}

func (n *altPlayer) AnnounceInitialPlayer(ip int) {
	var msg string

	if n.playerNumber != ip {
		msg = "121 You get the second move.\r\n"
	} else {
		msg = "120 You get the initial move.\r\n"
	}

	n.c.Write([]byte(msg))
}

func (n *altPlayer) AnnounceMove(pn int, move string) {
}

func (n *altPlayer) AnnounceRanking(ranking [][]int) {
}

func (n *altPlayer) Move() string {
	msg := "130 Please supply your move.  Your move is specified as 'row, col' where row and col are numbers between 1 and 3.\r\n"
	n.c.Write([]byte(msg))

	return ""
}

func (n *altPlayer) AssignPlayerNumber(ctx context.Context, pn int) {
	var msg string

	n.playerNumber = pn

	if pn == 0 {
		msg = "190 You are player 0.\r\n"
	} else if pn == 1 {
		msg = "191 You are player 1.\r\n"
	}
	n.c.Write([]byte(msg))
}
