package tictactoe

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
	if m.Code == 100 {
		return "100 foo"
	} else {
		return "200 bar"
	}
}
