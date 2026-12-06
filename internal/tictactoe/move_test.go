package tictactoe_test

import (
	"context"
	"fmt"
	ttt "github.com/ASoftwareGuyDoingHardware/games-in-go/internal/tictactoe"
	"testing"
)

type badMoveTestCase struct {
	player        int
	index         int
	move          string
	initialPlayer int
}

func TestBadMove(t *testing.T) {
	testcases := []badMoveTestCase{
		badMoveTestCase{player: 0, index: 0, move: "", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "x", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "4,1", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "5,1", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "3,1", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "-1,1", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1 1", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,x", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,4", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,5", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,3", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,-2", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,-1", initialPlayer: 0},
		badMoveTestCase{player: 0, index: 0, move: "1,1x", initialPlayer: 0},
	}

	for _, tc := range testcases {
		testBadMove(t, tc)
	}
}

var defaultPlayer0Moves = moveList{
	{move: "0,0", good: true},
	{move: "0,1", good: true},
	{move: "0,2", good: true},
}

var defaultPlayer1Moves = moveList{
	{move: "1,0", good: true},
	{move: "2,0", good: true},
	{move: "2,1", good: true},
}

type move struct {
	move string
	good bool
}
type moveList []move

func testBadMove(t *testing.T, tc badMoveTestCase) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	p0List := defaultPlayer0Moves
	p1List := defaultPlayer1Moves
	if tc.player == 0 {
		p0List = addBadMoveToList(p0List, tc)
	} else {
		p1List = addBadMoveToList(p1List, tc)
	}

	p0.moves = p0List
	p1.moves = p1List

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(tc.initialPlayer)
	g.Play(context.TODO())

	if p0.tracker.firstBadMove != -1 {
		var firstList, secondList moveList

		if tc.player == 0 {
			firstList, secondList = p0List, p1List
		} else {
			firstList, secondList = p1List, p0List
		}

		t.Errorf("for move sequences %v and %v play did not properly alternate on move %d", firstList, secondList, p0.tracker.firstBadMove)
	}
}

func listFromArray(array []string) moveList {
	list := make(moveList, len(array))
	for i, v := range array {
		list[i].move = v
		list[i].good = true
	}

	return list
}

func addBadMoveToList(list moveList, badData badMoveTestCase) moveList {
	badEntry := move{move: badData.move, good: false}
	initial := list[:badData.index]
	ending := list[badData.index:]

	result := append(moveList{}, initial...)
	result = append(result, badEntry)
	result = append(result, ending...)

	return result
}

/*
tests to force correction to code based on tests that used one
based index values instead of zero based values
*/
func TestGoodMoves(t *testing.T) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)
	p0List := defaultPlayer0Moves
	p1List := defaultPlayer1Moves

	p0.moves = p0List
	p1.moves = p1List

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(0)
	g.Play(context.TODO())

	if p0.tracker.firstBadMove != -1 {
		t.Errorf("for move sequences %v and %v play did not properly alternate on move %d", p0List, p1List, p0.tracker.firstBadMove)
	}
}

type multipleBadMovesTestCase struct {
	player        int
	index         int
	move          string
	numBadMoves   int
	initialPlayer int
}

func TestMultipleBadMovesRepeatRequestForMove(t *testing.T) {
	testcases := []multipleBadMovesTestCase{
		{player: 0, index: 0, move: "x,y", numBadMoves: 2, initialPlayer: 0},
		{player: 0, index: 0, move: "x,y", numBadMoves: 3, initialPlayer: 0},
	}

	for _, tc := range testcases {
		testMultipleBadMovesRepeatRequestForMove(t, tc)
	}
}

func testMultipleBadMovesRepeatRequestForMove(t *testing.T, tc multipleBadMovesTestCase) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	p0List := defaultPlayer0Moves
	p1List := defaultPlayer1Moves
	if tc.player == 0 {
		p0List = addRepeatedBadMoveToList(p0List, tc)
	} else {
		p1List = addRepeatedBadMoveToList(p1List, tc)
	}

	p0.moves = p0List
	p1.moves = p1List

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(tc.initialPlayer)
	g.Play(context.TODO())

	if p0.tracker.firstBadMove != -1 {
		var firstList, secondList moveList

		if tc.player == 0 {
			firstList, secondList = p0List, p1List
		} else {
			firstList, secondList = p1List, p0List
		}

		t.Errorf("for move sequences %v and %v play did not properly alternate on move %d", firstList, secondList, p0.tracker.firstBadMove)
	}
}

func addRepeatedBadMoveToList(list moveList, badData multipleBadMovesTestCase) moveList {
	badEntry := move{move: badData.move, good: false}
	initial := list[:badData.index]
	ending := list[badData.index:]

	result := append(moveList{}, initial...)
	for i := 0; i < badData.numBadMoves; i++ {
		result = append(result, badEntry)
	}

	result = append(result, ending...)

	return result
}

func TestGameRunsUntilSimpleWin(t *testing.T) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(0)
	g.Play(context.TODO())

	if want := 5; p0.tracker.lastMove != want {
		t.Errorf("for move sequences %v and %v last move = %d, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestGameRunsUntilSimpleWin2(t *testing.T) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	// If player 1 goes first, there will be six moves until
	// the game is over
	g.InitialPlayer(1)
	g.Play(context.TODO())

	if want := 6; p0.tracker.lastMove != want {
		t.Errorf("for move sequences %v and %v last move = %d, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestGameRunsUntilSimpleWin3(t *testing.T) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	// it still takes 6 moves if player 0's last two moves are played
	// in reverse order
	p0.moves[2], p0.moves[1] = p0.moves[1], p0.moves[2]

	g.InitialPlayer(1)
	g.Play(context.TODO())

	if want := 6; p0.tracker.lastMove != want {
		t.Errorf("for move sequences %v and %v last move = %d, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestGameRunsUntilThirdRowOwned(t *testing.T) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	p0.moves = moveList{
		{move: "2,0", good: true},
		{move: "2,1", good: true},
		{move: "2,2", good: true},
	}
	p1.moves = moveList{
		{move: "1,0", good: true},
		{move: "1,1", good: true},
	}

	g.InitialPlayer(0)
	g.Play(context.TODO())

	if want := 5; p0.tracker.lastMove != want {
		t.Errorf("for move sequences %v and %v last move = %d, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestCannotClaimOpponentsSquare(t *testing.T) {
	const initialPlayer = 0

	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	p0.moves = moveList{
		{move: "0,0", good: true},
		{move: "0,1", good: true},
		{move: "0,2", good: true},
	}
	p1.moves = moveList{
		{move: "0,0", good: false}, // player 0 already claimed 0,0
		{move: "2,0", good: true},
		{move: "2,1", good: true},
		{move: "2,2", good: true},
	}

	p0List := p0.moves
	p1List := p1.moves

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(initialPlayer)
	g.Play(context.TODO())

	if p1.tracker.firstBadMove != -1 {
		t.Errorf("for move sequences %v and %v play did not properly alternate on move %d", p0List, p1List, p0.tracker.firstBadMove)
	}
}

func TestGameContinuesIfThirdRowNotOwnedBySamePlayer(t *testing.T) {
	testGameContinuesIfThirdRowNotOwnedBySamePlayer(t, 0)
	testGameContinuesIfThirdRowNotOwnedBySamePlayer(t, 1)
}

func testGameContinuesIfThirdRowNotOwnedBySamePlayer(t *testing.T, winningPlayer int) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	winningMoves := moveList{
		{move: "0,0", good: true},
		{move: "0,1", good: true},
		{move: "2,2", good: true},
		{move: "0,2", good: true},
	}
	losingMoves := moveList{
		{move: "2,0", good: true},
		{move: "2,1", good: true},
		{move: "1,2", good: true},
		{move: "1,0", good: true},
	}

	if winningPlayer == 0 {
		p0.moves = winningMoves
		p1.moves = losingMoves
	} else {
		p0.moves = losingMoves
		p1.moves = winningMoves
	}

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(winningPlayer)
	g.Play(context.TODO())

	if want := 7; p0.tracker.lastMove != want {
		t.Errorf("For move sequences %v and %v play ended after %d moves, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestSimpleColumnWin(t *testing.T) {
	testSimpleColumnWin(t, 0, 0, 0)
	testSimpleColumnWin(t, 0, 0, 1)
	testSimpleColumnWin(t, 0, 0, 2)
	testSimpleColumnWin(t, 0, 1, 0)
	testSimpleColumnWin(t, 0, 1, 1)
	testSimpleColumnWin(t, 0, 1, 2)
}

func testSimpleColumnWin(t *testing.T, initialPlayer, winningPlayer int, column int) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	assignTracker(p0, p1)

	winningMoves := moveList{}
	losingMoves := moveList{}

	for m := 0; m < 3; m++ {
		wMove := fmt.Sprintf("%d,%d", m, column)
		winningMoves = append(winningMoves, move{move: wMove, good: true})
		// lMove will pick the same row as the winning move, but will
		// alternate choosing a column left/right of the winning move
		var offset int
		if m%2 == 0 {
			offset = 1
		} else {
			offset = 2
		}
		lMove := fmt.Sprintf("%d,%d", m, (column+offset)%3)
		losingMoves = append(losingMoves, move{move: lMove, good: true})
	}
	/* If the winner goes first, they will win on their third move and
	their opponent will only be able to play two moves.

	If the loser goes first, they will play three moves, each of which
	is follwed by a move by the winner.

	In each case, having three moves available for the loser is
	enough to ensure we reach an end game.
	*/

	if winningPlayer == 0 {
		p0.moves = winningMoves
		p1.moves = losingMoves
	} else {
		p0.moves = losingMoves
		p1.moves = winningMoves
	}

	t.Logf("winning column %d, winning player %d, initial player %d, player 0 moves %v, player1 moves %v\n", column, winningPlayer, initialPlayer, p0.moves, p1.moves)

	if initialPlayer == 0 {
		showBoardMoves(t, p0, p1)
	} else {
		showBoardMoves(t, p1, p0)
	}

	g.InitialPlayer(initialPlayer)
	g.Play(context.TODO())

	var want int
	if winningPlayer == initialPlayer {
		want = 5
	} else {
		want = 6
	}

	if p0.tracker.lastMove != want {
		t.Errorf("For move sequences %v and %v play ended after %d moves, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func showBoardMoves(t *testing.T, firstPlayer, secondPlayer *mockPlayer) {
	type square struct {
		owner   string
		moveNum int
	}
	squares := [3][3]square{}

	for i, m := range firstPlayer.moves {
		row, col := rowColumnFromMove(m.move)
		s := &squares[row][col]
		s.owner = "x"
		s.moveNum = i*2 + 1
	}

	for i, m := range secondPlayer.moves {
		row, col := rowColumnFromMove(m.move)
		s := &squares[row][col]
		s.owner = "o"
		s.moveNum = i*2 + 2
	}

	config := ""
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			s := &squares[r][c]
			if s.owner == "" {
				config += "-- "
			} else {
				config += fmt.Sprintf("%s%d ", s.owner, s.moveNum)
			}
		}
		config += "\n"
	}
	t.Log("Board configuration for X going first:\n" + config)
}

func rowColumnFromMove(m string) (row, col int) {
	n, err := fmt.Sscanf(m, "%d,%d", &row, &col)
	if n != 2 || err != nil {
		msg := fmt.Sprintf("bad move string %q", m)
		panic(msg)
	}

	return row, col
}

func TestSimpleRowWins(t *testing.T) {
	testSimpleRowWin(t, 0, 0, 1)
	testSimpleRowWin(t, 0, 1, 1)
	testSimpleRowWin(t, 0, 1, 2)
}

func testSimpleRowWin(t *testing.T, initialPlayer, winningPlayer int, row int) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	assignTracker(p0, p1)

	winningMoves := moveList{}
	losingMoves := moveList{}

	for m := 0; m < 3; m++ {
		wMove := fmt.Sprintf("%d,%d", row, m)
		winningMoves = append(winningMoves, move{move: wMove, good: true})
		// lMove will pick the same column as the winning move, but will
		// alternate choosing a row up/down of the winning move
		var offset int
		if m%2 == 0 {
			offset = 1
		} else {
			offset = 2
		}
		lMove := fmt.Sprintf("%d,%d", (row+offset)%3, m)
		losingMoves = append(losingMoves, move{move: lMove, good: true})
	}

	if winningPlayer == 0 {
		p0.moves = winningMoves
		p1.moves = losingMoves
	} else {
		p0.moves = losingMoves
		p1.moves = winningMoves
	}

	t.Logf("winning row %d, winning player %d, initial player %d, player 0 moves %v, player1 moves %v\n", row, winningPlayer, initialPlayer, p0.moves, p1.moves)

	if initialPlayer == 0 {
		showBoardMoves(t, p0, p1)
	} else {
		showBoardMoves(t, p1, p0)
	}

	g.InitialPlayer(initialPlayer)
	g.Play(context.TODO())

	var want int
	if winningPlayer == initialPlayer {
		want = 5
	} else {
		want = 6
	}

	if p0.tracker.lastMove != want {
		t.Errorf("For move sequences %v and %v play ended after %d moves, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestLeftToRighDownDiagonalWin(t *testing.T) {
	testLeftToRighDownDiagnoalWin(t, 0)
	testLeftToRighDownDiagnoalWin(t, 1)
}

func testLeftToRighDownDiagnoalWin(t *testing.T, winningPlayer int) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	assignTracker(p0, p1)

	winningMoves := moveList{
		{move: "0,0", good: true},
		{move: "1,1", good: true},
		{move: "2,2", good: true},
	}
	losingMoves := moveList{
		{move: "1,0", good: true},
		{move: "2,0", good: true},
		{move: "2,1", good: true},
		{move: "0,1", good: true},
	}

	if winningPlayer == 0 {
		p0.moves = winningMoves
		p1.moves = losingMoves
	} else {
		p1.moves = winningMoves
		p0.moves = losingMoves
	}

	t.Logf("winning left to right downward diagonal, winning player %d, player 0 moves %v, player1 moves %v\n", winningPlayer, p0.moves, p1.moves)
	if winningPlayer == 0 {
		showBoardMoves(t, p0, p1)
	} else {
		showBoardMoves(t, p1, p0)
	}

	g.InitialPlayer(winningPlayer)
	g.Play(context.TODO())

	if want := 5; p0.tracker.lastMove != want {
		t.Errorf("For move sequences %v and %v play ended after %d moves, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestDiagonalLeftToRightUpward(t *testing.T) {
	testDiagonalLeftToRightUpward(t, 0)
	testDiagonalLeftToRightUpward(t, 1)
}

func testDiagonalLeftToRightUpward(t *testing.T, winningPlayer int) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	assignTracker(p0, p1)

	winningMoves := moveList{
		{move: "0,2", good: true},
		{move: "1,1", good: true},
		{move: "2,1", good: true},
	}
	losingMoves := moveList{
		{move: "1,0", good: true},
		{move: "2,0", good: true},
		{move: "2,1", good: true},
		{move: "0,1", good: true},
	}

	if winningPlayer == 0 {
		p0.moves = winningMoves
		p1.moves = losingMoves
	} else {
		p1.moves = winningMoves
		p0.moves = losingMoves
	}

	t.Logf("winning left to right downward diagonal, winning player %d, player 0 moves %v, player1 moves %v\n", winningPlayer, p0.moves, p1.moves)
	if winningPlayer == 0 {
		showBoardMoves(t, p0, p1)
	} else {
		showBoardMoves(t, p1, p0)
	}

	g.InitialPlayer(winningPlayer)
	g.Play(context.TODO())

	if want := 5; p0.tracker.lastMove != want {
		t.Errorf("For move sequences %v and %v play ended after %d moves, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestGameOverOnDraw(t *testing.T) {
	testGameOverOnDraw(t, 0)
}

func testGameOverOnDraw(t *testing.T, initialPlayer int) {
	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	assignTracker(p0, p1)

	/*
		Final board config showing players (x,o) and move number
			x0 x8 o1
			o5 x2 x4
			x6 o7 o3
	*/
	initialMoves := moveList{
		{move: "0,0", good: true},
		{move: "1,1", good: true},
		{move: "1,2", good: true},
		{move: "2,0", good: true},
		{move: "0,1", good: true},
	}
	secondaryMoves := moveList{
		{move: "0,2", good: true},
		{move: "2,2", good: true},
		{move: "1,0", good: true},
		{move: "2,1", good: true},
	}

	if initialPlayer == 0 {
		p0.moves = initialMoves
		p1.moves = secondaryMoves
	} else {
		p1.moves = initialMoves
		p0.moves = secondaryMoves
	}

	t.Logf("game is a draw initial player %d, player 0 moves %v, player1 moves %v\n", initialPlayer, p0.moves, p1.moves)
	if initialPlayer == 0 {
		showBoardMoves(t, p0, p1)
	} else {
		showBoardMoves(t, p1, p0)
	}

	g.InitialPlayer(initialPlayer)
	g.Play(context.TODO())

	if want := 9; p0.tracker.lastMove != want {
		t.Errorf("For move sequences %v and %v play ended after %d moves, want %d", p0.moves, p1.moves, p0.tracker.lastMove, want)
	}
}

func TestAcceptMoveCalledAfterGoodMove(t *testing.T) {
	var initialPlayer = 0 // 0 or 1

	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(initialPlayer)

	g.Play(context.TODO())

	checkAllMovesAccepted(t, p0, false)
	checkAllMovesAccepted(t, p1, false)
}

func TestAcceptMoveOnlyCalledAfterMove(t *testing.T) {
	var initialPlayer = 0 // 0 or 1

	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(initialPlayer)

	g.Play(context.TODO())

	checkMovesAcceptedOnlyAfterMove := func(m *mockPlayer) {
		data := m.dataFromApp
		foundMove := false
		lastWasMove := false
		allGood := true

		for _, call := range data.callOrder {
			if call == acceptMove && !lastWasMove {
				allGood = false
			}
			if call == moveFunc {
				foundMove = true
				lastWasMove = true
			} else {
				lastWasMove = false
			}
		}

		if !foundMove {
			t.Fatalf("No calls to Move() recorded")
		}
		if !allGood {
			t.Errorf("At least one call to AcceptMove() was not preceeded by a call to Move(); moves = %v, call sequence = %v", m.moves, data.callOrder)
		}
	}

	t.Logf("checking player 0 call ordering")
	checkMovesAcceptedOnlyAfterMove(p0)
	t.Logf("checking player 1 call ordering")
	checkMovesAcceptedOnlyAfterMove(p1)
}

func TestMoveMethodCallIsFollowedByAcceptOrRejectMoveCall(t *testing.T) {
	var initialPlayer = 0

	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)
	p0Moves := moveList{
		{move: "5,23", good: false},
	}
	p0Moves = append(p0Moves, defaultPlayer0Moves...)
	p0.moves = p0Moves

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(initialPlayer)

	g.Play(context.TODO())

	checkAllMovesAccepted(t, p0, true)
}

func TestRejectMoveCalledAfterBadMove(t *testing.T) {
	const initialPlayer = 0

	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	p0Moves := moveList{
		{move: "5,23", good: false},
	}
	p0Moves = append(p0Moves, defaultPlayer0Moves...)
	p0.moves = p0Moves

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(initialPlayer)

	g.Play(context.TODO())

	rejectMoveCalled := false
	lastWasMove := false
	allGood := true
	for _, call := range p0.dataFromApp.callOrder {
		if call == rejectMove {
			rejectMoveCalled = true
			if !lastWasMove {
				allGood = false
			}
		}

		lastWasMove = call == moveFunc
	}

	if !rejectMoveCalled {
		t.Errorf("With move sequence %v want RejectMove() to be called", p0.moves)
	}
	if !allGood {
		t.Errorf("At least one call to RejectMove() was not preceeded by a call to Move().  Call sequence %v", p0.dataFromApp.callOrder)
	}
}

func TestRejectMoveCalledAfterBadMoveForPlayer1(t *testing.T) {
	const initialPlayer = 0

	g := ttt.New()
	p0, p1 := newMockPlayer(0), newMockPlayer(1)

	p1Moves := moveList{
		{move: "5,23", good: false},
	}
	p1Moves = append(p1Moves, defaultPlayer1Moves...)
	p1.moves = p1Moves

	assignTracker(p0, p1)
	g.AssignPlayer(context.Background(), 0, p0)
	g.AssignPlayer(context.Background(), 1, p1)

	g.InitialPlayer(initialPlayer)

	g.Play(context.TODO())

	rejectMoveCalled := false
	lastWasMove := false
	allGood := true
	for _, call := range p1.dataFromApp.callOrder {
		if call == rejectMove {
			rejectMoveCalled = true
			if !lastWasMove {
				allGood = false
			}
		}

		lastWasMove = call == moveFunc
	}

	if !rejectMoveCalled {
		t.Errorf("With move sequence %v want RejectMove() to be called", p0.moves)
	}
	if !allGood {
		t.Errorf("At least one call to RejectMove() was not preceeded by a call to Move().  Call sequence %v", p0.dataFromApp.callOrder)
	}
}

func checkAllMovesAccepted(t *testing.T, m *mockPlayer, allowRejects bool) {
	data := m.dataFromApp
	foundMove := false
	lastWasMove := false
	allGood := true

	for _, call := range data.callOrder {
		if lastWasMove {
			lastWasMove = false
			if allowRejects {
				isAcceptOrReject := call == acceptMove || call == rejectMove
				if !isAcceptOrReject {
					allGood = false
				}
			} else {
				if call != acceptMove {
					allGood = false
				}
			}
		}
		if call == moveFunc {
			foundMove = true
			lastWasMove = true
		}
	}
	if lastWasMove {
		allGood = false
	}

	if !foundMove {
		t.Fatalf("No calls to Move() recorded")
	}
	if !allGood {
		if !allowRejects {
			t.Errorf("At least one call to Move() was not followed by a call to AcceptMove(); moves = %v, call sequence = %v", m.moves, data.callOrder)
		} else {

			t.Errorf("At least one call to Move() was not followed by a call to AcceptMove() or RejectMove(); moves = %v, call sequence = %v", m.moves, data.callOrder)
		}
	}
}
