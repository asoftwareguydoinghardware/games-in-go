package tictactoeserver

import (
	"context"
	ttt "github.com/ASoftwareGuyDoingHardware/games-in-go/internal/tictactoe"
	"log"
	"net"
	"testing"
	"testing/synctest"
)

func TestRunGamesExists(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mock mockListen2
		var ctx context.Context = context.Background()
		conf := newConfig(&mock)

		runGames(ctx, conf)
	})
}

func TestMembersOfConfigType(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var conf config
		var l net.Listener

		conf.listener = l
		conf.printf = log.Printf

		var g game
		g = ttt.New()
		conf.game = func() game { return g }

		_ = conf
	})
}

func TestNewPlayerExists(t *testing.T) {
	var p *player
	var c net.Conn

	p = newPlayer(c)
	_ = p
}

func TestAcceptMoveMethodExists(t *testing.T) {
	var c net.Conn
	var n nullNetConn

	c = &n

	p := newPlayer(c)
	p.AcceptMove()
}

func TestRejectMoveMethodExists(t *testing.T) {
	var c net.Conn
	var n nullNetConn
	var code int
	var message string

	c = &n

	p := newPlayer(c)
	p.RejectMove(code, message)
}
