package tictactoe

type MoveError struct {
	Code ErrorCode
}

type ErrorCode int

func (m MoveError) Error() (str string) {
	return
}
