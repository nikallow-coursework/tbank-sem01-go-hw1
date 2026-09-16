package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const wordLength = 5

var ErrInvalidWord = errors.New("invalid word")

func normalizeWord(word string) (string, error) {
	if !utf8.ValidString(word) {
		return "", fmt.Errorf("%w: word contains invalid UTF-8", ErrInvalidWord)
	}

	word = strings.TrimSpace(word)
	word = strings.ToLower(word)

	// Normalize decomposed 'ё' and 'й'.
	word = strings.ReplaceAll(word, "е\u0308", "ё")
	word = strings.ReplaceAll(word, "и\u0306", "й")

	count := utf8.RuneCountInString(word)
	if count != wordLength {
		return "", fmt.Errorf("%w: word must have %d letters, got %d", ErrInvalidWord, wordLength, count)
	}

	for _, r := range word {
		if !isRussianLetter(r) {
			return "", fmt.Errorf("%w: word must contain only Russian letters, got %q", ErrInvalidWord, r)
		}
	}

	return word, nil
}

func isRussianLetter(r rune) bool {
	return ('а' <= r && r <= 'я') || r == 'ё'
}
