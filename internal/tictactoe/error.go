package tictactoe

type MoveError struct{}

func (m MoveError) Error() (str string) {
	return
}
