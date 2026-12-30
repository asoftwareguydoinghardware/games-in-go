package tictactoe

import "fmt"

type MoveError struct {
	Code StatusCode
	Msg  StatusMsg
}

type StatusCode int
type StatusMsg string

const (
	BadFormat      StatusCode = 400
	SquareOccupied StatusCode = 401
	BadRow         StatusCode = 402
	BadCol         StatusCode = 403
)

func (m MoveError) Error() (str string) {
	return fmt.Sprintf("%03d %s", m.Code, m.Msg)
}
