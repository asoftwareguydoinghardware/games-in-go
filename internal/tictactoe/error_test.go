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
	_ = me

	if !ok {
		t.Errorf("After marking 0,0 as occupied, validateMove(%q) did not return a MoveError type value", move)
	}
}
