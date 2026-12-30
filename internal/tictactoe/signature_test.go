package tictactoe_test

import (
	"context"
	ttt "github.com/ASoftwareGuyDoingHardware/games-in-go/internal/tictactoe"
	"testing"
)

func TestNewExists(t *testing.T) {
	var _ = struct{ g *ttt.Game }{ttt.New()}
}

func TestAssignPlayerContextExists(t *testing.T) {
	playerNum := 0
	player := newMockPlayer(0)
	g := ttt.New()
	ctx := context.Background()

	g.AssignPlayer(ctx, playerNum, player)
}

func TestInitialPlayerExists(t *testing.T) {
	g := ttt.New()
	g.InitialPlayer(0)
}

func TestPlayExists(t *testing.T) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)
	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)
	g.InitialPlayer(0)
	g.Play(context.Background())
}

func TestRankingExists(t *testing.T) {
	var results [][]int

	g := ttt.New()
	results = g.Ranking()
	_ = results
}

func TestPlayerInterfaceHasAcceptMove(t *testing.T) {
	var p ttt.Player
	var m mockPlayer

	p = &m

	p.AcceptMove()
}

func TestPlayerInterfaceHasRejectMove(t *testing.T) {
	var p ttt.Player
	var m mockPlayer
	var code int
	var msg string

	p = &m

	p.RejectMove(code, msg)
}

func TestTypeMoveErrorExists(t *testing.T) {
	var err ttt.MoveError

	_ = err
}

func TestTypeMoveErrorImplementsErrorInteface(t *testing.T) {
	var err error
	var moveError ttt.MoveError

	err = moveError
	_ = err
}

func TestTypeMoveErrorHasCodeMember(t *testing.T) {
	var err ttt.MoveError
	var _ = struct{ x ttt.StatusCode }{err.Code}
	var _ = struct{ x ttt.StatusMsg }{err.Msg}
}

func TestHaveKeyConstants(t *testing.T) {
	const (
		_ = ttt.SquareOccupied
		_ = ttt.BadFormat
		_ = ttt.BadRow
		_ = ttt.BadCol
	)

	if have, want := ttt.SquareOccupied, ttt.StatusCode(401); have != want {
		t.Errorf("Constant SquareOccupied = %d, want %d for protocol enforcement", have, want)
	}

	if have, want := ttt.BadFormat, ttt.StatusCode(400); have != want {
		t.Errorf("Constant BadFormat = %d, want %d for protocol enforcement", have, want)
	}

	if have, want := ttt.BadRow, ttt.StatusCode(402); have != want {
		t.Errorf("Constant BadRow = %d, want %d for protocol enforcement", have, want)
	}

	if have, want := ttt.BadCol, ttt.StatusCode(403); have != want {
		t.Errorf("Constant BadCol = %d, want %d for protocol enforcement", have, want)
	}
}

func TestKeyConstantsHaveCorrectType(t *testing.T) {
	if _, ok := any(ttt.BadFormat).(ttt.StatusCode); !ok {
		t.Errorf("BadFormat must be type StatusCode")
	}
	if _, ok := any(ttt.SquareOccupied).(ttt.StatusCode); !ok {
		t.Errorf("SquareOccupied must be type StatusCode")
	}
	if _, ok := any(ttt.BadRow).(ttt.StatusCode); !ok {
		t.Errorf("BadRow must be type StatusCode")
	}
	if _, ok := any(ttt.BadCol).(ttt.StatusCode); !ok {
		t.Errorf("BadCol must be type StatusCode")
	}
}
