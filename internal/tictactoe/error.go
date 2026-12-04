package tictactoe

type MoveError struct {
	Code int
}

func (m MoveError) Error() (str string) {
	return
}
