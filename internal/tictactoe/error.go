package tictactoe

type MoveError struct {
	Code ErrorCode
}

type ErrorCode int

const (
	ErrBadFormat      = 400
	ErrSquareOccupied = 401
)

func (m MoveError) Error() (str string) {
	return
}
