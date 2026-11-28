package tictactoeserver

import (
	"context"
	"net"
)

type altPlayer struct {
	playerNumber int
}

func newPlayer(c net.Conn) (np *altPlayer) {
	var p altPlayer

	return &p
}

func (n *altPlayer) AnnounceInitialPlayer(ip int) {
}

func (n *altPlayer) AnnounceMove(pn int, move string) {
}

func (n *altPlayer) AnnounceRanking(ranking [][]int) {
}

func (n *altPlayer) Move() string {
	return ""
}

func (n *altPlayer) AssignPlayerNumber(ctx context.Context, pn int) {
	n.playerNumber = 42
}
