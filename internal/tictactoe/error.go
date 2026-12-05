package tictactoe

type MoveError struct {
	Code StatusCode
}

type StatusCode int

const (
	BadFormat      StatusCode = 400
	SquareOccupied StatusCode = 401
	BadRow         StatusCode = 402
	BadCol         StatusCode = 403
)

func (m MoveError) Error() (str string) {
	return
}
