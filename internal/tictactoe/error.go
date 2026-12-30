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
	switch m.Code {
	case 100:
		return "100 foo"
	case 200:
		return "200 bar"
	case 201:
		return "201 foobar"
	}
	return ""

}
