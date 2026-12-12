package tictactoeserver

import (
	"context"
	"fmt"
	"net"
)

type player struct {
	playerNumber int
	c            net.Conn
}

func newPlayer(c net.Conn) (np *player) {
	var p player

	p.c = c

	return &p
}

func (p *player) AnnounceInitialPlayer(ip int) {
	var msg string

	if p.playerNumber != ip {
		msg = "121 You get the second move.\r\n"
	} else {
		msg = "120 You get the initial move.\r\n"
	}

	p.c.Write([]byte(msg))
}

func (p *player) AnnounceMove(pn int, move string) {
	if pn == p.playerNumber {
		return
	}

	msg := "141 Your opponent's move is "

	var row, col int
	fmt.Sscanf(move, "%d,%d", &row, &col)
	msg += fmt.Sprintf("%d, %d.\r\n", col+1, row+1)

	p.c.Write([]byte(msg))
}

func (p *player) AnnounceRanking(ranking [][]int) {
	var msg string

	switch {
	case len(ranking[0]) == 2:
		msg = "161 You tied.  Game was a draw.\r\n"
	case p.playerNumber != ranking[0][0]:
		msg = "162 You Lost.\r\n"
	default:
		msg = "160 You won.\r\n"
	}

	p.c.Write([]byte(msg))
}

func (p *player) Move() string {
	msg := "130 Please supply your move.  Your move is specified as 'column, row' where column and row are numbers between 1 and 3.\r\n"
	p.c.Write([]byte(msg))

	var row, col int
	// input as column, row (or x, y) to help humans
	// if the input fails to scan, then either row or col will maintain its default value of zero.  The Sprintf() that follows will construct an invalid move (-1 for row and/or col) which will be rejected by the main game code.
	_, _ = fmt.Fscanf(p.c, "%d,%d", &col, &row)

	// output as row, column to be more code friendly
	move := fmt.Sprintf("%d,%d\n", row-1, col-1)
	return move
}

func (p *player) AssignPlayerNumber(ctx context.Context, pn int) {
	var msg string

	p.playerNumber = pn

	switch pn {
	case 0:
		msg = "190 You are player 0.\r\n"
	case 1:
		msg = "191 You are player 1.\r\n"
	}
	p.c.Write([]byte(msg))
}

func (p *player) AcceptMove() {
	msg := "200 Your move was good.\r\n"
	p.c.Write([]byte(msg))
}

func (p *player) RejectMove(code int, message string) {
	// msg := strconv.Itoa(code) + " " + message + ".\r\n"
	msg := fmt.Sprintf("%03d %s.\r\n", code, message)
	p.c.Write([]byte(msg))
}
