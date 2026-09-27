package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDeterministic(t *testing.T) {
	const input = "1\nарбуз\nарбуз\nарбуз\nарбуз\nарбуз\nарбуз\n2\n"

	runOnce := func() string {
		t.Helper()

		seed := int64(42)
		var out bytes.Buffer

		if err := run(strings.NewReader(input), &out, &seed); err != nil {
			t.Fatalf("run() returned error: %v", err)
		}

		return out.String()
	}

	first := runOnce()
	second := runOnce()

	if first != second {
		t.Errorf("run() outputs with the same seed differ:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	if !strings.Contains(first, "Неудача.") {
		t.Errorf("run() output = %q, want a completed losing game", first)
	}
}

func TestFormatGuess(t *testing.T) {
	tests := []struct {
		name   string
		result GuessResult
		want   string
	}{
		{
			name: "mixed_marks",
			result: GuessResult{
				Guess: "арбуз",
				Marks: [wordLength]LetterMark{
					MarkAbsent,
					MarkMisplaced,
					MarkAbsent,
					MarkCorrect,
					MarkMisplaced,
				},
			},
			want: "❌🟡❌✅🟡 арбуз",
		},
		{
			name: "all_correct",
			result: GuessResult{
				Guess: "лимон",
				Marks: [wordLength]LetterMark{
					MarkCorrect,
					MarkCorrect,
					MarkCorrect,
					MarkCorrect,
					MarkCorrect,
				},
			},
			want: "✅✅✅✅✅ лимон",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatGuess(tc.result); got != tc.want {
				t.Errorf("formatGuess(%+v) = %q, want %q", tc.result, got, tc.want)
			}
		})
	}
}

func TestAttemptWord(t *testing.T) {
	tests := []struct {
		name     string
		attempts int
		want     string
	}{
		{name: "1", attempts: 1, want: "попытку"},
		{name: "2", attempts: 2, want: "попытки"},
		{name: "5", attempts: 5, want: "попыток"},
		{name: "11", attempts: 11, want: "попыток"},
		{name: "14", attempts: 14, want: "попыток"},
		{name: "21", attempts: 21, want: "попытку"},
		{name: "23", attempts: 23, want: "попытки"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := attemptWord(tc.attempts); got != tc.want {
				t.Errorf("attemptWord(%d) = %q, want %q", tc.attempts, got, tc.want)
			}
		})
	}
}
