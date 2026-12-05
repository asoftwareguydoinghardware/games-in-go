package tictactoe_test

import (
	"context"
	ttt "github.com/ASoftwareGuyDoingHardware/games-in-go/internal/tictactoe"
	"testing"
)

func TestNewExists(t *testing.T) {
	var game *ttt.Game

	game = ttt.New()
	_ = game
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
	var code ttt.ErrorCode

	code = err.Code
	_ = code
}

func TestHaveKeyConstants(t *testing.T) {
	const (
		_ = ttt.ErrSquareOccupied
		_ = ttt.ErrBadFormat
		_ = ttt.ErrBadRow
		_ = ttt.ErrBadCol
	)

	if have, want := ttt.ErrSquareOccupied, ttt.ErrorCode(401); have != want {
		t.Errorf("Constant ErrSquareOccupied = %d, want %d for protocol enforcement", have, want)
	}

	if have, want := ttt.ErrBadFormat, ttt.ErrorCode(400); have != want {
		t.Errorf("Constant ErrBadFormat = %d, want %d for protocol enforcement", have, want)
	}

	if have, want := ttt.ErrBadRow, ttt.ErrorCode(402); have != want {
		t.Errorf("Constant ErrBadFormat = %d, want %d for protocol enforcement", have, want)
	}

	if have, want := ttt.ErrBadCol, ttt.ErrorCode(403); have != want {
		t.Errorf("Constant ErrBadCol = %d, want %d for protocol enforcement", have, want)
	}
}

func TestKeyConstantsHaveCorrectType(t *testing.T) {
	if _, ok := any(ttt.ErrBadFormat).(ttt.ErrorCode); !ok {
		t.Errorf("ErrBadFormat must be type ErrorCode")
	}
	if _, ok := any(ttt.ErrSquareOccupied).(ttt.ErrorCode); !ok {
		t.Errorf("ErrSquareOccupied must be type ErrorCode")
	}
	if _, ok := any(ttt.ErrBadRow).(ttt.ErrorCode); !ok {
		t.Errorf("ErrBadRow must be type ErrorCode")
	}
	if _, ok := any(ttt.ErrBadCol).(ttt.ErrorCode); !ok {
		t.Errorf("ErrBadCol must be type ErrorCode")
	}
}
