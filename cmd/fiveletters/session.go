package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// GameStatus represents the current state of a game.
type GameStatus string

const (
	// StatusInProgress indicates that the game can accept guesses.
	StatusInProgress GameStatus = "IN_PROGRESS"
	// StatusWin indicates that the answer has been guessed.
	StatusWin GameStatus = "WIN"
	// StatusLose indicates that no attempts remain.
	StatusLose GameStatus = "LOSE"
)

var ErrInvalidMaxAttempts = errors.New("invalid max attempts")

// GameSession represents the state of one game.
type GameSession struct {
	dictionary   map[string]struct{}
	answer       string
	maxAttempts  int
	usedAttempts int
	history      []GuessResult
	status       GameStatus
}

// StartGame creates a new game session.
func StartGame(dictionary []string, maxAttempts int, seed int64) (GameSession, error) {
	if maxAttempts <= 0 {
		return GameSession{}, fmt.Errorf("max attempts must be positive: %w", ErrInvalidMaxAttempts)
	}

	normalizedWords, err := normalizeDictionary(dictionary)
	if err != nil {
		return GameSession{}, fmt.Errorf("normalize dictionary: %w", err)
	}

	rng := rand.New(rand.NewSource(seed))
	answer := normalizedWords[rng.Intn(len(normalizedWords))]
	wordSet := make(map[string]struct{}, len(normalizedWords))
	for _, word := range normalizedWords {
		wordSet[word] = struct{}{}
	}

	session := GameSession{
		dictionary:   wordSet,
		answer:       answer,
		maxAttempts:  maxAttempts,
		usedAttempts: 0,
		history:      []GuessResult{},
		status:       StatusInProgress,
	}

	return session, nil
}
