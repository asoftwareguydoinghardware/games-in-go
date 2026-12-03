package tictactoe_test

import "context"
import "fmt"

type methodCode int

const (
	acceptMove methodCode = iota
	announceInitialPlayer
	announceMove
	announceRanking
	moveFunc // to prevent name clash with type move in move_test.go
	assignPlayerNumber
	rejectMove
)

func (mc methodCode) String() (s string) {
	switch mc {
	case acceptMove:
		return "acceptMove"
	case announceInitialPlayer:
		return "announceInitialPlayer"
	case announceMove:
		return "announceMove"
	case announceRanking:
		return "announceRanking"
	case moveFunc:
		return "moveFunc"
	case assignPlayerNumber:
		return "assignPlayerNumber"
	case rejectMove:
		return "rejectMove"
	default:
		return "???"
	}
}

type appData struct {
	announceRankingCalled bool
	announcedRanking      [][]int

	assignedPlayerNum bool
	playerNum         int
	ctx               context.Context

	announcedInitialPlayer bool
	initialPlayer          int

	announcedMoves []announcedMove

	moveCalled bool

	callOrder []methodCode
}

type announcedMove struct {
	player int
	move   string
}

type mockPlayer struct {
	dataFromApp appData

	playerNum         int
	tracker           *tracker
	iAmPlayer1        bool
	moves             moveList
	currentPlayerMove int
}

type trackerState int

const (
	wantInitialMove trackerState = iota
	wantPlayer1Move
	wantPlayer2Move
	otherState
)

type tracker struct {
	state                  trackerState
	mockPlayerForFirstMove int
	mockPlayersAlternated  bool
	currentTrackerMove     int
	firstBadMove           int
	lastMove               int
}

func newMockPlayer(playerNum int) (newPlayer *mockPlayer) {
	var m mockPlayer

	m.playerNum = playerNum
	if playerNum == 0 {
		m.moves = defaultPlayer0Moves
	} else {
		m.moves = defaultPlayer1Moves
	}
	return &m
}

func (m *mockPlayer) AcceptMove() {
	m.dataFromApp.callOrder = append(m.dataFromApp.callOrder, acceptMove)
}

func (m *mockPlayer) AnnounceRanking(ranking [][]int) {
	m.dataFromApp.announceRankingCalled = true
	m.dataFromApp.announcedRanking = ranking
}

func (m *mockPlayer) AssignPlayerNumber(ctx context.Context, pn int) {
	m.dataFromApp.callOrder = append(m.dataFromApp.callOrder, assignPlayerNumber)
	m.dataFromApp.assignedPlayerNum = true
	m.dataFromApp.playerNum = pn
	m.dataFromApp.ctx = ctx
}

func (m *mockPlayer) AnnounceInitialPlayer(player int) {
	m.dataFromApp.callOrder = append(m.dataFromApp.callOrder, announceInitialPlayer)
	m.dataFromApp.announcedInitialPlayer = true
	m.dataFromApp.initialPlayer = player
}

func (m *mockPlayer) AnnounceMove(player int, move string) {
	m.dataFromApp.callOrder = append(m.dataFromApp.callOrder, announceMove)
	data := announcedMove{player: player, move: move}
	m.dataFromApp.announcedMoves = append(m.dataFromApp.announcedMoves, data)
}

func (m *mockPlayer) Move() string {
	m.dataFromApp.callOrder = append(m.dataFromApp.callOrder, moveFunc)
	tracker := m.tracker
	m.dataFromApp.moveCalled = true

	switch tracker.state {
	case wantInitialMove:
		if m.iAmPlayer1 {
			tracker.state = wantPlayer2Move
		} else {
			tracker.state = wantPlayer1Move
		}
		tracker.mockPlayerForFirstMove = m.playerNum
		tracker.mockPlayersAlternated = true
	case wantPlayer1Move:
		tracker.state = wantPlayer2Move
		if !m.iAmPlayer1 {
			tracker.mockPlayersAlternated = false
			if tracker.firstBadMove == -1 {
				tracker.firstBadMove = tracker.currentTrackerMove
			}
		}
	case wantPlayer2Move:
		tracker.state = wantPlayer1Move
		if m.iAmPlayer1 {
			tracker.mockPlayersAlternated = false
			if tracker.firstBadMove == -1 {
				tracker.firstBadMove = tracker.currentTrackerMove
			}
		}
	}

	if m.currentPlayerMove >= len(m.moves) {
		msg := fmt.Sprintf("internal error, want to return move %d, but last move index is %d, player %d, moves %v", m.currentPlayerMove, len(m.moves)-1, m.playerNum, m.moves)
		panic(msg)
	}

	move := m.moves[m.currentPlayerMove]
	m.currentPlayerMove++
	if !move.good {
		if m.iAmPlayer1 {
			tracker.state = wantPlayer1Move
		} else {
			tracker.state = wantPlayer2Move
		}
	}

	tracker.currentTrackerMove++
	tracker.lastMove = tracker.currentTrackerMove

	return move.move
}

func (m *mockPlayer) RejectMove(code int, msg string) {
	m.dataFromApp.callOrder = append(m.dataFromApp.callOrder, rejectMove)
}

func assignTracker(m1 *mockPlayer, m2 *mockPlayer) {
	var t tracker

	t.state = wantInitialMove
	t.mockPlayerForFirstMove = -1
	t.mockPlayersAlternated = false
	t.firstBadMove = -1
	t.lastMove = 0

	m1.tracker = &t
	m2.tracker = &t

	m1.iAmPlayer1 = true
	m2.iAmPlayer1 = false
}
