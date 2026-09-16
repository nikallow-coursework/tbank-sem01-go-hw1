package main

import (
	"errors"
	"slices"
	"testing"
)

func TestStartGame(t *testing.T) {
	tests := []struct {
		name           string
		dictionary     []string
		maxAttempts    int
		seed           int64
		wantDictionary []string
		wantAnswer     string
	}{
		{
			name:           "single_word",
			dictionary:     []string{"арбуз"},
			maxAttempts:    6,
			seed:           52,
			wantDictionary: []string{"арбуз"},
			wantAnswer:     "арбуз",
		},
		{
			name:           "normalized_dictionary",
			dictionary:     []string{" КоВе\u0308Р "},
			maxAttempts:    1,
			seed:           52,
			wantDictionary: []string{"ковёр"},
			wantAnswer:     "ковёр",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := StartGame(tc.dictionary, tc.maxAttempts, tc.seed)
			if err != nil {
				t.Fatalf("StartGame(%q, %d, %d) returned error: %v", tc.dictionary, tc.maxAttempts, tc.seed, err)
			}

			if !slices.Equal(got.dictionary, tc.wantDictionary) {
				t.Errorf("dictionary = %q, want %q", got.dictionary, tc.wantDictionary)
			}
			if got.answer != tc.wantAnswer {
				t.Errorf("answer = %q, want %q", got.answer, tc.wantAnswer)
			}
			if got.maxAttempts != tc.maxAttempts {
				t.Errorf("maxAttempts = %d, want %d", got.maxAttempts, tc.maxAttempts)
			}
			if got.usedAttempts != 0 {
				t.Errorf("usedAttempts = %d, want 0", got.usedAttempts)
			}
			if len(got.history) != 0 {
				t.Errorf("history = %q, want no guesses", got.history)
			}
			if got.status != StatusInProgress {
				t.Errorf("status = %q, want %q", got.status, StatusInProgress)
			}
		})
	}
}

func TestStartGameInvalid(t *testing.T) {
	tests := []struct {
		name        string
		dictionary  []string
		maxAttempts int
		seed        int64
		wantErr     error
		wantWordErr bool
	}{
		{
			name:        "zero_max_attempts",
			dictionary:  []string{"арбуз"},
			maxAttempts: 0,
			seed:        52,
			wantErr:     ErrInvalidMaxAttempts,
		},
		{
			name:        "negative_max_attempts",
			dictionary:  []string{"арбуз"},
			maxAttempts: -1,
			seed:        52,
			wantErr:     ErrInvalidMaxAttempts,
		},
		{
			name:        "empty_dictionary",
			dictionary:  nil,
			maxAttempts: 6,
			seed:        52,
			wantErr:     ErrEmptyDictionary,
		},
		{
			name:        "invalid_word",
			dictionary:  []string{"арб1з"},
			maxAttempts: 6,
			seed:        52,
			wantErr:     ErrInvalidDictionary,
			wantWordErr: true,
		},
		{
			name:        "duplicate_after_normalization",
			dictionary:  []string{"арбуз", " АрБуЗ "},
			maxAttempts: 6,
			seed:        52,
			wantErr:     ErrInvalidDictionary,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := StartGame(tc.dictionary, tc.maxAttempts, tc.seed)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("StartGame(%q, %d, %d) error = %v, want %v", tc.dictionary, tc.maxAttempts, tc.seed, err, tc.wantErr)
			}
			if gotWordErr := errors.Is(err, ErrInvalidWord); gotWordErr != tc.wantWordErr {
				t.Errorf("StartGame wraps ErrInvalidWord = %t, want %t", gotWordErr, tc.wantWordErr)
			}
			if got.dictionary != nil || got.answer != "" || got.maxAttempts != 0 ||
				got.usedAttempts != 0 || got.history != nil || got.status != "" {
				t.Errorf("StartGame returned session = %+v, want zero GameSession", got)
			}
		})
	}
}

func TestStartGameDeterministic(t *testing.T) {
	t.Run("same_seed", func(t *testing.T) {
		dictionary := []string{"лимон", "арбуз", "банан"}
		const seed int64 = 52
		first, err := StartGame(dictionary, 6, seed)
		if err != nil {
			t.Fatalf("first StartGame returned error: %v", err)
		}
		second, err := StartGame(dictionary, 6, seed)
		if err != nil {
			t.Fatalf("second StartGame returned error: %v", err)
		}

		if first.answer != second.answer {
			t.Errorf("answers with the same seed differ: %q and %q", first.answer, second.answer)
		}
	})
}

func TestStartGameIndependentDictionary(t *testing.T) {
	t.Run("input_changed_after_start", func(t *testing.T) {
		dictionary := []string{"арбуз", "лимон"}
		got, err := StartGame(dictionary, 6, 52)
		if err != nil {
			t.Fatalf("StartGame returned error: %v", err)
		}

		dictionary[0] = "банан"
		dictionary[1] = "чайка"
		wantDictionary := []string{"арбуз", "лимон"}
		if !slices.Equal(got.dictionary, wantDictionary) {
			t.Errorf("dictionary after input change = %q, want %q", got.dictionary, wantDictionary)
		}
		if !slices.Contains(got.dictionary, got.answer) {
			t.Errorf("answer = %q, want a word from the session dictionary %q", got.answer, got.dictionary)
		}
	})
}
