package tictactoeserver

import (
	"context"
	"errors"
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
		p := newPlayer(n)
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
		defer c.Close()
		defer s.Close()

		p := newPlayer(s)

		go p.AssignPlayerNumber(context.TODO(), playerNumber)

		c.SetDeadline(time.Now().Add(time.Second))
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
	synctest.Test(t, func(t *testing.T) {
		badPlayerNumbers := []int{23, 78}

		for _, bad := range badPlayerNumbers {
			c, s := net.Pipe()
			defer c.Close()
			defer s.Close()

			p := newPlayer(s)

			go p.AssignPlayerNumber(context.TODO(), bad)

			c.SetDeadline(time.Now().Add(time.Second))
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
		defer c.Close()
		defer s.Close()

		p := newPlayer(s)

		go p.AssignPlayerNumber(context.TODO(), playerNumber)

		c.SetDeadline(time.Now().Add(time.Second))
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
		playerNumbers := []int{0}

		for _, pn := range playerNumbers {
			c, s := net.Pipe()
			defer c.Close()
			defer s.Close()

			p := newPlayer(s)
			go func() {
				p.AssignPlayerNumber(context.TODO(), pn)
				p.AnnounceInitialPlayer(pn)
			}()
			set2SecondTimeout(c)

			buf := make([]byte, 100)
			c.Read(buf) // ignore response 190/191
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
