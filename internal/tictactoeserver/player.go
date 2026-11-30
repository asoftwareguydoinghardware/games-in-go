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

	if n.playerNumber == 1 && ip == 0 || n.playerNumber == 0 && ip == 1 {
		msg = "121 You get the second move.\r\n"
		n.c.Write([]byte(msg))
		return
	} else {
		msg = "120 You get the initial move.\r\n"
		n.c.Write([]byte(msg))
		return
	}
}

func (n *altPlayer) AnnounceMove(pn int, move string) {
}

func (n *altPlayer) AnnounceRanking(ranking [][]int) {
}

func (n *altPlayer) Move() string {
	return ""
}

func (n *altPlayer) AssignPlayerNumber(ctx context.Context, pn int) {
	n.playerNumber = pn
	if pn == 0 {
		msg := "190 You are player 0.\r\n"
		n.c.Write([]byte(msg))
	} else if pn == 1 {
		msg := "191 You are player 1.\r\n"
		n.c.Write([]byte(msg))
	}

}
