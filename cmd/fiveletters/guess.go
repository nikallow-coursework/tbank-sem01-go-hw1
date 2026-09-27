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
	if err := validateSessionForGuess(session); err != nil {
		return GuessResult{}, err
	}

	normalizedGuess, err := normalizeWord(guess)
	if err != nil {
		return GuessResult{}, err
	}

	if _, exists := session.dictionary[normalizedGuess]; !exists {
		return GuessResult{}, fmt.Errorf("%w: guess %q", ErrWordNotInDictionary, normalizedGuess)
	}

	result := GuessResult{
		Guess: normalizedGuess,
		Marks: evaluateGuess(normalizedGuess, session.answer),
	}

	session.history = append(session.history, result)
	session.usedAttempts++

	if normalizedGuess == session.answer {
		session.status = StatusWin
	} else if session.usedAttempts == session.maxAttempts {
		session.status = StatusLose
	}

	return result, nil
}

// validateSessionForGuess checks whether a session can accept a guess.
func validateSessionForGuess(session *GameSession) error {
	if session == nil {
		return ErrInvalidSession
	}

	switch session.status {
	case StatusWin, StatusLose:
		return ErrGameFinished
	case StatusInProgress:
	default:
		return fmt.Errorf("%w: unknown status %q", ErrInvalidSession, session.status)
	}

	if session.maxAttempts <= 0 {
		return fmt.Errorf("%w: got %d, want a positive number", ErrInvalidSession, session.maxAttempts)
	}

	if len(session.dictionary) == 0 {
		return fmt.Errorf("%w: dictionary is empty", ErrInvalidSession)
	}

	if session.answer == "" {
		return fmt.Errorf("%w: answer is empty", ErrInvalidSession)
	}

	if _, exists := session.dictionary[session.answer]; !exists {
		return fmt.Errorf("%w: answer is not in the dictionary", ErrInvalidSession)
	}

	if session.usedAttempts < 0 {
		return fmt.Errorf("%w: used attempts cannot be negative", ErrInvalidSession)
	}

	if session.usedAttempts >= session.maxAttempts {
		return fmt.Errorf("%w: no attempts remain for this game", ErrInvalidSession)
	}

	if len(session.history) != session.usedAttempts {
		return fmt.Errorf(
			"%w: history length %d does not match used attempts %d",
			ErrInvalidSession,
			len(session.history),
			session.usedAttempts,
		)
	}

	return nil
}

// evaluateGuess calculates letter marks for a guess.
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
