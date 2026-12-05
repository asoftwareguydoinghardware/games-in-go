package tictactoe

type MoveError struct {
	Code ErrorCode
}

type ErrorCode int

const (
	ErrBadFormat      ErrorCode = 400
	ErrSquareOccupied ErrorCode = 401
	ErrBadRow         ErrorCode = 402
	ErrBadCol         ErrorCode = 403
)

func (m MoveError) Error() (str string) {
	return
}
