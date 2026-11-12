package game

import (
	"errors"
	"testing"
)

func TestGuessLosesAfterSixMisses(t *testing.T) {
	var s State
	wantClips := []int{2, 4, 7, 11, 16, PreviewSeconds}
	for i, want := range wantClips {
		var err error
		s, err = s.Guess(5, 0) // skip counts like a wrong guess
		if err != nil {
			t.Fatal(err)
		}
		if s.ClipSec() != want || s.AttemptsLeft() != MaxAttempts-1-i {
			t.Errorf("after %d misses: clip %d left %d, want clip %d left %d", i+1, s.ClipSec(), s.AttemptsLeft(), want, MaxAttempts-1-i)
		}
	}
	if !s.Finished() || s.Solved {
		t.Errorf("state = %+v, want finished unsolved", s)
	}
	if _, err := s.Guess(5, 5); !errors.Is(err, ErrFinished) {
		t.Errorf("guess after loss: err = %v, want ErrFinished", err)
	}
}

func TestGuessCorrect(t *testing.T) {
	s, _ := State{}.Guess(5, 9)
	s, _ = s.Guess(5, 5)
	if !s.Solved || !s.Finished() || s.Attempts != 1 || s.AttemptsLeft() != 0 {
		t.Errorf("state = %+v", s)
	}
	if _, err := s.Guess(5, 5); !errors.Is(err, ErrFinished) {
		t.Errorf("guess after win: err = %v, want ErrFinished", err)
	}
}

func TestStartState(t *testing.T) {
	var s State
	if s.ClipSec() != 1 || s.AttemptsLeft() != 6 || s.Finished() {
		t.Errorf("start: clip %d left %d finished %v", s.ClipSec(), s.AttemptsLeft(), s.Finished())
	}
}
