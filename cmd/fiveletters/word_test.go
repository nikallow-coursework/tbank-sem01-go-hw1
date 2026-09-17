package main

import (
	"errors"
	"testing"
)

func TestNormalizeWord(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "already_normalized",
			input: "арбуз",
			want:  "арбуз",
		},
		{
			name:  "mixed_case",
			input: "АрБуЗ",
			want:  "арбуз",
		},
		{
			name:  "surrounding_whitespace",
			input: "\u00A0 \tарбуз\r\n\u2003",
			want:  "арбуз",
		},
		{
			name:  "decomposed_yo",
			input: "кове\u0308р",
			want:  "ковёр",
		},
		{
			name:  "decomposed_short_i",
			input: "чаи\u0306ка",
			want:  "чайка",
		},
		{
			name:  "combined_normalization",
			input: " \tЕ\u0308И\u0306Е\u0308И\u0306А\n",
			want:  "ёйёйа",
		},
		{
			name:  "plain_e_is_preserved",
			input: "ковер",
			want:  "ковер",
		},
		{
			name:  "plain_i_is_preserved",
			input: "лимон",
			want:  "лимон",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeWord(tc.input)
			if err != nil {
				t.Fatalf("normalizeWord(%q) returned error: %v", tc.input, err)
			}

			if got != tc.want {
				t.Errorf("normalizeWord(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalizeWordInvalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: " \t\n\u00A0",
		},
		{
			name:  "too_short",
			input: "слон",
		},
		{
			name:  "too_long",
			input: "машина",
		},
		{
			name:  "latin_a",
			input: "aрбуз",
		},
		{
			name:  "internal_space",
			input: "ар уз",
		},
		{
			name:  "invalid_character",
			input: "ар!уз",
		},
		{
			name:  "unsupported_combining_mark",
			input: "арбу\u0301",
		},
		{
			name:  "invalid_utf8",
			input: "\xff",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeWord(tc.input)

			if !errors.Is(err, ErrInvalidWord) {
				t.Errorf("normalizeWord(%q) error = %v, want %v", tc.input, err, ErrInvalidWord)
			}
		})
	}
}

func TestNormalizeWordIdempotent(t *testing.T) {
	inputs := []string{
		"арбуз",
		"АрБуЗ",
		"  арбуз  ",
		"кове\u0308р",
		"чаи\u0306ка",
	}

	for _, input := range inputs {
		once, err := normalizeWord(input)
		if err != nil {
			t.Fatalf("normalizeWord(%q) returned error: %v", input, err)
		}

		twice, err := normalizeWord(once)
		if err != nil {
			t.Fatalf("normalizeWord(%q) returned error: %v", once, err)
		}

		if twice != once {
			t.Errorf("normalizeWord is not idempotent: first = %q, second = %q", once, twice)
		}
	}
}

func TestIsRussianLetter(t *testing.T) {
	for r := '\u0430'; r <= '\u044f'; r++ { // а..я
		if !isRussianLetter(r) {
			t.Errorf("isRussianLetter(%q) = false, want true", r)
		}
	}

	if !isRussianLetter('\u0451') { // ё
		t.Errorf("isRussianLetter(%q) = false, want true", '\u0451')
	}

	invalid := []rune{
		'\u0410', // Cyrillic capital 'А'
		'\u0061', // Latin small 'a'
		'\u0031', // digit '1'
		'\u045e', // Cyrillic letter 'ў'
	}

	for _, r := range invalid {
		if isRussianLetter(r) {
			t.Errorf("isRussianLetter(%q) = true, want false", r)
		}
	}
}
