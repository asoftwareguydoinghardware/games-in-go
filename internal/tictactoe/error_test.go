package tictactoe

import (
	"errors"
	"fmt"
	"strings"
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

	if have, want := me.Code, SquareOccupied; have != want {
		t.Errorf("After marking 0,0 as occupied, validateMove(%q) returned err.Code = %d, want %d", move, have, want)
	}
}

func TestValidateMoveReturnsMoveErrorForBadlyFormattedMoves(t *testing.T) {
	type testCase struct {
		move              string
		wantErrorCode     StatusCode
		wantMsgComponents []string
	}

	const format = "%d,%d%c"

	_, fredErr := fmt.Sscanf("fred", format, new(int), new(int), new(byte))
	_, newlineErr := fmt.Sscanf("1,\n2", format, new(int), new(int), new(byte))

	badMoves := []testCase{
		{move: "", wantErrorCode: BadFormat, wantMsgComponents: []string{`Sscanf("") did not recognize input as two integers.`}},
		{move: "fred", wantErrorCode: BadFormat, wantMsgComponents: []string{fmt.Sprintf("Sscanf(%q) did not recognize input: %v.", "fred", fredErr)}},
		{move: "5,0", wantErrorCode: BadRow, wantMsgComponents: []string{"Bad row", "5", "valid range is [0..2]"}},
		{move: "6,0", wantErrorCode: BadRow, wantMsgComponents: []string{"Bad row", "6", "valid range is [0..2]"}},
		{move: "0,5", wantErrorCode: BadCol, wantMsgComponents: []string{"Bad column", "5", "valid range is [0..2]"}},
		{move: "0,6", wantErrorCode: BadCol, wantMsgComponents: []string{"Bad column", "6", "valid range is [0..2]"}},
		{move: "1,\n2", wantErrorCode: BadFormat, wantMsgComponents: []string{fmt.Sprintf("Sscanf(%q) did not recognize input: %v.", "1,\n2", newlineErr)}},
		{move: "1,2x", wantErrorCode: BadFormat, wantMsgComponents: []string{`Sscanf("1,2x") did not recognize input: extra characters after column value.`}},
		{move: "1,1y", wantErrorCode: BadFormat, wantMsgComponents: []string{`Sscanf("1,1y") did not recognize input: extra characters after column value.`}},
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

			for _, want := range tc.wantMsgComponents {
				if !strings.Contains(string(me.Msg), want) {
					t.Errorf("validateMove(%q)'s MoveError.Msg = %q, want to contain %q", move, me.Msg, want)
				}
			}
		})
	}
}

func TestErrorReturnsCodeAndMsg(t *testing.T) {
	type testCase struct {
		code StatusCode
		msg  StatusMsg
		want string
	}
	testCases := []testCase{
		{code: 100, msg: "foo", want: "100 foo"},
		{code: 200, msg: "bar", want: "200 bar"},
		{code: 201, msg: "foobar", want: "201 foobar"},
		{code: 201, msg: "gotcha!", want: "201 gotcha!"},
		{code: 1, msg: "foo", want: "001 foo"},
	}

	var me MoveError

	for _, tc := range testCases {
		me.Code = tc.code
		me.Msg = tc.msg

		if have, want := me.Error(), tc.want; have != want {
			t.Errorf("For MoveError with Code %d and Msg %q want Error() = %q, have %q", me.Code, me.Msg, want, have)
		}
	}
}
