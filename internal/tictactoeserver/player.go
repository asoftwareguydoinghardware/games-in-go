package tictactoeserver

import (
	"context"
	"net"
	"time"
)

type altPlayer struct {
	playerNumber int
}

func newPlayer(c net.Conn) (np *altPlayer) {
	var p altPlayer

	return &p
}

func (n altPlayer) AnnounceInitialPlayer(ip int) {
}

func (n altPlayer) AnnounceMove(pn int, move string) {
}

func (n altPlayer) AnnounceRanking(ranking [][]int) {
}

func (n altPlayer) Move() string {
	return ""
}

func (n altPlayer) AssignPlayerNumber(ctx context.Context, pn int) {
}

func (p altPlayer) Close() (err error) {
	return
}

func (p altPlayer) LocalAddr() (n net.Addr) {
	return
}

func (p altPlayer) Read([]byte) (n int, err error) {
	return
}

func (p altPlayer) RemoteAddr() (n net.Addr) {
	return
}

func (p altPlayer) SetDeadline(time.Time) (err error) {
	return
}

func (p altPlayer) SetReadDeadline(time.Time) (err error) {
	return
}

func (p altPlayer) SetWriteDeadline(time.Time) (err error) {
	return
}

func (p altPlayer) Write([]byte) (n int, err error) {
	return n, err
}
