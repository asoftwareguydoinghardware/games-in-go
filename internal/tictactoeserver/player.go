package tictactoeserver

import (
	"context"
	"fmt"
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

func (p *altPlayer) AnnounceInitialPlayer(ip int) {
	var msg string

	if p.playerNumber != ip {
		msg = "121 You get the second move.\r\n"
	} else {
		msg = "120 You get the initial move.\r\n"
	}

	p.c.Write([]byte(msg))
}

func (p *altPlayer) AnnounceMove(pn int, move string) {
	if pn == p.playerNumber {
		return
	}

	msg := "141 Your opponent's move is "

	var row, col int
	fmt.Sscanf(move, "%d,%d", &row, &col)
	msg += fmt.Sprintf("%d, %d.\r\n", col+1, row+1)

	p.c.Write([]byte(msg))
}

func (p *altPlayer) AnnounceRanking(ranking [][]int) {
	if p.playerNumber == 1 && ranking[0][0] == 0 {
		msg := "162 You Lost.\r\n"
		p.c.Write([]byte(msg))
		return
	}
	if ranking[0][0] == 1 && p.playerNumber == 0 {
		msg := "162 You Lost.\r\n"
		p.c.Write([]byte(msg))
		return
	}
	msg := "160 You won.\r\n"
	p.c.Write([]byte(msg))
}

func (p *altPlayer) Move() string {
	msg := "130 Please supply your move.  Your move is specified as 'column, row' where column and row are numbers between 1 and 3.\r\n"
	p.c.Write([]byte(msg))

	var row, col int
	// input as column, row (or x, y) to help humans
	fmt.Fscanf(p.c, "%d,%d", &col, &row)

	// output as row, column to be more code friendly
	move := fmt.Sprintf("%d,%d\n", row-1, col-1)
	return move
}

func (p *altPlayer) AssignPlayerNumber(ctx context.Context, pn int) {
	var msg string

	p.playerNumber = pn

	if pn == 0 {
		msg = "190 You are player 0.\r\n"
	} else if pn == 1 {
		msg = "191 You are player 1.\r\n"
	}
	p.c.Write([]byte(msg))
}
