package tictactoe

import (
	"errors"
	"testing"
)

func TestValidateMoveReturnsSquareOccupied(t *testing.T) {
	const move = "0,0"
	var g = new(Game)
	var me MoveError

	g.squareOwner[0][0] = player0
	err := g.validateMove(move)
	ok := errors.As(err, &me)

	if !ok {
		t.Fatalf("After marking 0,0 as occupied, validateMove(%q) did not return a MoveError type value", move)
	}

	if have, want := me.Code, ErrSquareOccupied; have != want {
		t.Errorf("After marking 0,0 as occupied, validateMove(%q) returned err.Code = %d, want %d", move, have, want)
	}
}

func TestValidateMoveReturnsMoveErrorForBadlyFormattedMoves(t *testing.T) {
	type testCase struct {
		move              string
		wantErrorCode     ErrorCode
		wantMsgComponents []string
	}
	badMoves := []testCase{
		{move: "", wantErrorCode: ErrBadFormat},
		{move: "fred", wantErrorCode: ErrBadFormat},
		{move: "5,0", wantErrorCode: ErrBadRow},
		{move: "0,5", wantErrorCode: ErrBadCol},
	}

	for _, tc := range badMoves {
		move := tc.move
		t.Run(move, func(t *testing.T) {
			var me MoveError

			g := new(Game)
			err := g.validateMove(move)

			ok := errors.As(err, &me)
			if !ok {
				t.Fatalf("validateMove(%q) did not return type MoveError", move)
			}

			if have, want := me.Code, tc.wantErrorCode; tc.wantErrorCode != 0 && have != want {
				t.Errorf("validateMove(%q)'s MoveError.Code = %d want %d", move, have, want)
			}
		})
	}
}
