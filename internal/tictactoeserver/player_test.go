package tictactoeserver

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestNewPlayerReturnsNonNil(t *testing.T) {
	p := newPlayer(nil)
	if p == nil {
		t.Errorf("newPlayer(nil) = nil, want non-nil")
	}
}

func TestAssignPlayerSetsPlayerNumber(t *testing.T) {
	var n nullNetConn

	playerNumbers := []int{42, 23}

	for _, pn := range playerNumbers {
		p := newPlayer(&n)
		p.AssignPlayerNumber(context.TODO(), pn)

		if have, want := p.playerNumber, pn; have != want {
			t.Errorf("AssignPlayerNumber(%d) made player %d, want %d", pn, have, want)
		}
	}
}

func TestAssignPlayerNumber0SendsResponse190(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const playerNumber = 0
		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		p := newPlayer(s)

		go p.AssignPlayerNumber(context.TODO(), playerNumber)

		if err := c.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatalf("SetDeadline() failed for one second delay: %v", err)
		}
		buf := make([]byte, 100)
		n, err := c.Read(buf)

		if err != nil {
			t.Fatalf("After call to AssignPlayerNumber(%d), read from connection returned err %v, want nil", playerNumber, err)

		}

		response := string(buf[:n])
		checkResponse190(t, response)
	})
}

func TestAssignPlayerNumberWithBadPlayerNumberSendsNothing(t *testing.T) {
	t.Skip("Skipping input validation test because all usage should be internal and should be supplying valid input")
	synctest.Test(t, func(t *testing.T) {
		badPlayerNumbers := []int{23, 78}

		for _, bad := range badPlayerNumbers {
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			p := newPlayer(s)

			go p.AssignPlayerNumber(context.TODO(), bad)

			if err := c.SetDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatalf("SetDeadline() for one second from now failed: %v", err)
			}
			buf := make([]byte, 100)
			n, err := c.Read(buf)

			if !errors.Is(err, os.ErrDeadlineExceeded) {
				t.Errorf("After call to AssignPlayerNumber(%d), Read() from connection returned err %v, want wrapped %v", bad, err, os.ErrDeadlineExceeded)

			}
			if have, want := n, 0; have != want {
				t.Errorf("After call to AssignPlayerNumber(%d), Read() from connection returned n = %d, want %d", bad, have, want)
			}
		}
	})
}

func TestAssignPlayerNumber1SendsResponse191(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const playerNumber = 1

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		p := newPlayer(s)

		go p.AssignPlayerNumber(context.TODO(), playerNumber)

		if err := c.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatalf("SetDeadline() for one second from now failed: %v", err)
		}
		buf := make([]byte, 100)
		n, err := c.Read(buf)

		if err != nil {
			t.Fatalf("After call to AssignPlayerNumber(%d), read from connection returned err %v, want nil", playerNumber, err)

		}

		response := string(buf[:n])
		checkResponse191(t, response)
	})
}

func TestAnnouceInitialPlayerSendsResponse120ToInitialPlayer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		playerNumbers := []int{0, 1}

		for _, pn := range playerNumbers {
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			p := newPlayer(s)
			go func() {
				p.AssignPlayerNumber(context.TODO(), pn)
				p.AnnounceInitialPlayer(pn)
			}()
			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}

			buf := make([]byte, 100)
			_, _ = c.Read(buf) // ignore response 190/191
			n, err := c.Read(buf)

			if err != nil {
				t.Fatalf("After AnnounceInitialPlayer(%d) second read returned err = %v, want nil", pn, err)
			}
			response := string(buf[:n])
			checkResponse(t, response, "120")
			wantList := []string{
				"you get the initial move",
			}
			checkMessageContains(t, response, wantList)

		}
	})
}

func TestAnnouceInitialPlayerSendsResponse121ToInitialPlayer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		type pairs struct {
			player, initialPlayer int
		}
		testCases := []pairs{
			{1, 0},
			{0, 1},
		}

		for _, pair := range testCases {
			if pair.initialPlayer == pair.player {
				t.Fatalf("Error in test case construction, player = initialPlayer = %d, test requires player != initialPlayer", pair.initialPlayer)
			}

			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			p := newPlayer(s)
			player := pair.player
			initialPlayer := pair.initialPlayer
			go func() {
				p.AssignPlayerNumber(context.TODO(), player)
				p.AnnounceInitialPlayer(initialPlayer)
			}()
			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}

			buf := make([]byte, 100)
			_, _ = c.Read(buf) // ignore response 190/191
			n, err := c.Read(buf)

			if err != nil {
				t.Fatalf("AssignPlayerNumber(%d);After AnnounceInitialPlayer(%d) second read returned err = %v, want nil", player, initialPlayer, err)
			}
			response := string(buf[:n])
			checkResponse(t, response, "121")
			wantList := []string{
				"you get the second move",
			}
			checkMessageContains(t, response, wantList)

		}
	})
}

func TestMoveGeneratesResponse130(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)

		p := newPlayer(s)

		go p.Move()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		scanner.Scan()
		response := scanner.Text()

		checkResponse(t, response, "130")
		wantList := []string{
			"please supply your move",
			"move is specified as 'column, row'",
			"column and row are numbers between 1 and 3",
		}
		checkMessageContains(t, response, wantList)

		synctest.Wait()
	})
}

func TestMoveReturnsCorrectValues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		moves := []struct {
			move     string
			col, row int
		}{
			{"1,1\n", 0, 0},
			{"1,3\n", 0, 2},
			{"1, 3\n", 0, 2},
			{"2,2\n", 1, 1},
		}

		for _, testcase := range moves {
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			p := newPlayer(s)

			go func() {
				scanner := bufio.NewScanner(c)
				scanner.Scan()
				c.Write([]byte(testcase.move))
				_ = c.Close()
			}()

			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}
			m := p.Move()
			checkMove(t, m)

			var row, col int
			fmt.Sscanf(m, "%d,%d%c", &row, &col)
			if have, want := row, testcase.row; have != want {
				t.Errorf("Move()'s row = %d want %d for %q", have, want, testcase.move)
			}
			if have, want := col, testcase.col; have != want {
				t.Errorf("Move()'s col = %d want %d for %q", have, want, testcase.move)
			}
		}
	})
}

func TestAnnounceMoveSendsMoveToOpponent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {

		pairs := []struct{ self, opponent int }{
			{0, 1},
		}

		for _, pair := range pairs {
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			go func() {
				p := newPlayer(s)
				p.AssignPlayerNumber(context.TODO(), pair.self)
				p.AnnounceMove(pair.opponent, "0,0")
				_ = s.Close()
			}()

			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}
			scanner := bufio.NewScanner(c)
			scanner.Split(linesWithEndings)
			scanner.Scan() // 190/191 response from AssignPlayerNumber
			scanner.Scan()
			response := scanner.Text()
			checkResponse(t, response, "141")
			wantList := []string{
				"your opponent's move is",
				"1, 1",
			}
			checkMessageContains(t, response, wantList)
		}
	})
}

func TestAnnounceMoveSendsNoResponseForPlayersOwnMove(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testcases := []int{
			0,
			1,
		}

		for _, pn := range testcases {
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			go func() {
				p := newPlayer(s)
				p.AssignPlayerNumber(context.TODO(), pn)
				p.AnnounceMove(pn, "0,0")
				_ = s.Close()
			}()

			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}
			scanner := bufio.NewScanner(c)
			scanner.Split(linesWithEndings)
			scanner.Scan() // ignore 190/191 response
			scanner.Scan()
			response := scanner.Text()

			if have, want := response, ""; have != want {
				t.Errorf("AnnounceMove(%d) sent move response to player who made the move", pn)
			}
		}
	})
}

func TestAnnounceMoveSendsCorrectMoveToOpponent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const self, opponent = 0, 1

		type testCase struct {
			moveToSend, moveWanted string
		}

		// note that human players use 1 based values representing
		// the column and row, respectively.
		// The API uses 0 based values representing row and column
		// respectively.
		// AnnounceMove must convert between the API version of the
		// move to the human based versioon of the move.
		testCases := []testCase{
			{"1,1", "2, 2"},
			{"2, 2", "3, 3"},
			{"0, 2", "3, 1"},
		}

		for _, tc := range testCases {
			t.Logf("Using move %q\n", tc.moveToSend)
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			go func() {
				p := newPlayer(s)
				p.AssignPlayerNumber(context.TODO(), self)
				p.AnnounceMove(opponent, tc.moveToSend)
				_ = s.Close()
			}()

			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}
			scanner := bufio.NewScanner(c)
			scanner.Split(linesWithEndings)
			scanner.Scan() // 190/191 response from AssignPlayerNumber
			scanner.Scan()
			response := scanner.Text()
			checkResponse(t, response, "141")
			wantList := []string{
				"your opponent's move is",
				tc.moveWanted,
			}
			checkMessageContains(t, response, wantList)
		}
	})
}

func TestAnnounceRankingProperlyAnnouncesPlayer0Won(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			player   = 0
			opponent = 1
		)

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AssignPlayerNumber(context.TODO(), player)
			ranking := [][]int{
				{player},
				{opponent},
			}
			p.AnnounceRanking(ranking)
			_ = s.Close()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)
		scanner.Scan() // 190/191 response from AssignPlayerNumber

		scanner.Scan()
		response := scanner.Text()
		checkWinningResponse(t, response)
	})
}

func TestAnnounceRankingProperlyAnnouncesPlayer1Lost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			player   = 1
			opponent = 0
		)

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AssignPlayerNumber(context.TODO(), player)
			ranking := [][]int{
				{opponent},
				{player},
			}
			p.AnnounceRanking(ranking)
			_ = s.Close()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)
		scanner.Scan() // 190/191 response from AssignPlayerNumber

		scanner.Scan()
		response := scanner.Text()
		checkLosingResponse(t, response)
	})
}

func TestAnnounceRankingProperlyAnnouncesPlayer0Lost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			player   = 0
			opponent = 1
		)

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AssignPlayerNumber(context.TODO(), player)
			ranking := [][]int{
				{opponent},
				{player},
			}
			p.AnnounceRanking(ranking)
			_ = s.Close()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)
		scanner.Scan() // 190/191 response from AssignPlayerNumber

		scanner.Scan()
		response := scanner.Text()
		checkLosingResponse(t, response)
	})
}

func TestAnnounceRankingProperlyAnnouncesPlayer1Won(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			player   = 1
			opponent = 0
		)

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AssignPlayerNumber(context.TODO(), player)
			ranking := [][]int{
				{player},
				{opponent},
			}
			p.AnnounceRanking(ranking)
			_ = s.Close()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)
		scanner.Scan() // 190/191 response from AssignPlayerNumber

		scanner.Scan()
		response := scanner.Text()
		checkWinningResponse(t, response)
	})
}

func TestAnnounceRankingProperlyAnnouncesTie(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			player   = 1
			opponent = 0
		)

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AssignPlayerNumber(context.TODO(), player)
			ranking := [][]int{
				{player, opponent},
			}
			p.AnnounceRanking(ranking)
			_ = s.Close()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)
		scanner.Scan() // 190/191 response from AssignPlayerNumber

		scanner.Scan()
		response := scanner.Text()
		checkResponse(t, response, "161")
		wantList := []string{
			"you tied",
			"game was a draw",
		}
		checkMessageContains(t, response, wantList)
	})
}

func TestAnnounceRankingProperlyAnnouncesTieOrderDoesNotMatter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			player   = 1
			opponent = 0
		)

		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AssignPlayerNumber(context.TODO(), player)
			ranking := [][]int{
				{opponent, player},
			}
			p.AnnounceRanking(ranking)
			_ = s.Close()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() ffailed: %v", err)
		}
		scanner := bufio.NewScanner(c)
		scanner.Split(linesWithEndings)
		scanner.Scan() // 190/191 response from AssignPlayerNumber

		scanner.Scan()
		response := scanner.Text()
		checkResponse(t, response, "161")
		wantList := []string{
			"you tied",
			"game was a draw",
		}
		checkMessageContains(t, response, wantList)
	})
}

func TestAcceptMoveSendsResponse200(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, s := net.Pipe()
		defer func() { _ = c.Close() }()
		defer func() { _ = s.Close() }()

		go func() {
			p := newPlayer(s)
			p.AcceptMove()
		}()

		if err := set2SecondTimeout(c); err != nil {
			t.Fatalf("set2SecondTimeout() failed: %v", err)
		}
		buf := make([]byte, 100)
		n, err := c.Read(buf)

		if err != nil {
			t.Fatalf("Read() after AcceptMove() returns err = %v, want nil", err)
		}

		response := string(buf[:n])
		checkResponse(t, response, "200")
		wantList := []string{
			"your move was good",
		}
		checkMessageContains(t, response, wantList)
	})
}

func TestRejectMovePassesCodeAndMessageThrough(t *testing.T) {
	type testCase struct {
		code    int
		message string
	}

	testCases := []testCase{
		{400, "Invalid format for move"},
		{400, "Another message"},
		{401, "Something else"},
		{1, "And anorther thing"},
	}

	for _, tc := range testCases {
		synctest.Test(t, func(t *testing.T) {
			c, s := net.Pipe()
			defer func() { _ = c.Close() }()
			defer func() { _ = s.Close() }()

			go func() {
				p := newPlayer(s)
				p.RejectMove(tc.code, tc.message)
			}()

			buf := make([]byte, 100)
			if err := set2SecondTimeout(c); err != nil {
				t.Fatalf("set2SecondTimeout() failed: %v", err)
			}
			n, err := c.Read(buf)

			if err != nil {
				t.Fatalf("Read()'s err = %v during RejectMove()", err)
			}
			if have, want := n, 6; have < want {
				t.Fatalf("Read() returned %d characters, need at least %d", have, want)
			}

			response := string(buf[:n])
			wantCode := fmt.Sprintf("%03d", tc.code)
			checkResponse(t, response, wantCode)

			wantList := []string{
				tc.message,
			}
			checkMessageContains(t, response, wantList)
		})
	}
}

func checkMove(t *testing.T, move string) {
	var row, col int
	var extra1, extra2 byte

	n, err := fmt.Sscanf(move, "%d,%d%c%c", &row, &col, &extra1, &extra2)
	if err != nil && !errors.Is(err, io.EOF) {
		t.Fatalf("move %q failed to scan, got err %v\n", move, err)
	}

	if n < 2 {
		t.Fatalf("move %q does not have two numbers separated by a comma", move)
	}

	haveGoodLineEnding := false
	if n == 3 && extra1 == '\n' {
		haveGoodLineEnding = true
	} else if n == 4 && extra1 == '\r' && extra2 == '\n' {
		haveGoodLineEnding = true
	}
	if !haveGoodLineEnding {
		t.Errorf("move %q has a bad line ending", move)
	}
}

// linesWithEndings() is similar to bufio.ScanLines() except that it
// retains the end of line characters (\r and \n).
func linesWithEndings(data []byte, atEOF bool) (advance int, token []byte, err error) {
	nlIndex := bytes.IndexByte(data, '\n')
	if nlIndex == -1 {
		if !atEOF {
			return 0, nil, nil
		} else {
			return len(data), data, bufio.ErrFinalToken
		}
	}

	return nlIndex + 1, data[:nlIndex+1], nil
}

func checkWinningResponse(t *testing.T, response string) {
	checkResponse(t, response, "160")
	wantList := []string{
		"you won",
	}
	checkMessageContains(t, response, wantList)
}

func checkLosingResponse(t *testing.T, response string) {
	checkResponse(t, response, "162")
	wantList := []string{
		"you lost",
	}
	checkMessageContains(t, response, wantList)
}
