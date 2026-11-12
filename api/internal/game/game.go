// Package game holds the Mode 1 rules: how long the clip is and when a round ends.
package game

import "errors"

// ClipSeconds[i] is the clip length after i wrong guesses or skips.
var ClipSeconds = [...]int{1, 2, 4, 7, 11, 16}

const (
	MaxAttempts = len(ClipSeconds)
	// PreviewSeconds is the full Deezer preview, played once the round is over.
	PreviewSeconds = 30
)

var ErrFinished = errors.New("round already finished")

type State struct {
	Attempts int // wrong guesses and skips so far
	Solved   bool
}

func (s State) Finished() bool { return s.Solved || s.Attempts >= MaxAttempts }

func (s State) AttemptsLeft() int {
	if s.Finished() {
		return 0
	}
	return MaxAttempts - s.Attempts
}

func (s State) ClipSec() int {
	if s.Finished() {
		return PreviewSeconds
	}
	return ClipSeconds[s.Attempts]
}

// Guess applies one guess against the answer; guessID 0 means skip.
func (s State) Guess(answerID, guessID int64) (State, error) {
	if s.Finished() {
		return s, ErrFinished
	}
	if guessID != 0 && guessID == answerID {
		s.Solved = true
		return s, nil
	}
	s.Attempts++
	return s, nil
}
