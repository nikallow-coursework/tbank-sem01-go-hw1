package main

import (
	"errors"
	"fmt"
)

type LetterMark uint8

const (
	MarkAbsent LetterMark = iota
	MarkCorrect
	MarkMisplaced
)

var (
	ErrInvalidSession      = errors.New("invalid game session")
	ErrGameFinished        = errors.New("game is finished")
	ErrWordNotInDictionary = errors.New("word is not in the game dictionary")
)

// GuessResult represents the result of one accepted guess.
type GuessResult struct {
	Guess string
	Marks [wordLength]LetterMark
}

// ApplyGuess validates and applies a guess to the session.
func ApplyGuess(session *GameSession, guess string) (GuessResult, error) {
	if session == nil {
		return GuessResult{}, ErrInvalidSession
	}

	switch session.status {
	case StatusWin, StatusLose:
		return GuessResult{}, ErrGameFinished
	case StatusInProgress:
		if session.maxAttempts <= 0 || len(session.dictionary) == 0 || session.answer == "" {
			return GuessResult{}, ErrInvalidSession
		}
	default:
		return GuessResult{}, ErrInvalidSession
	}

	normalizedGuess, err := normalizeWord(guess)
	if err != nil {
		return GuessResult{}, fmt.Errorf("normalize guess: %w", err)
	}

	if _, exists := session.dictionary[normalizedGuess]; !exists {
		return GuessResult{}, fmt.Errorf("guess %q: %w", normalizedGuess, ErrWordNotInDictionary)
	}

	return GuessResult{Guess: normalizedGuess}, nil
}

func evaluateGuess(guess, answer string) [wordLength]LetterMark {
	guessRunes := []rune(guess)
	answerRunes := []rune(answer)

	var marks [wordLength]LetterMark
	for i := range marks {
		marks[i] = MarkAbsent
	}

	remaining := make(map[rune]int)

	for i, guessRune := range guessRunes {
		if guessRune == answerRunes[i] {
			marks[i] = MarkCorrect
			continue
		}

		remaining[answerRunes[i]]++
	}

	for i, guessRune := range guessRunes {
		if marks[i] == MarkCorrect {
			continue
		}

		if remaining[guessRune] > 0 {
			marks[i] = MarkMisplaced
			remaining[guessRune]--
		}
	}

	return marks
}
