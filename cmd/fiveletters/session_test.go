package main

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
)

func TestStartGame(t *testing.T) {
	tests := []struct {
		name           string
		dictionary     []string
		maxAttempts    int
		seed           int64
		wantAnswer     string
		wantDictionary map[string]struct{}
	}{
		{
			name:           "single_word",
			dictionary:     []string{"арбуз"},
			maxAttempts:    6,
			seed:           52,
			wantAnswer:     "арбуз",
			wantDictionary: map[string]struct{}{"арбуз": {}},
		},
		{
			name:           "normalized_dictionary",
			dictionary:     []string{" КоВе\u0308Р "},
			maxAttempts:    1,
			seed:           52,
			wantAnswer:     "ковёр",
			wantDictionary: map[string]struct{}{"ковёр": {}},
		},
		{
			name:        "multiple_normalized_words",
			dictionary:  []string{" АрБуЗ ", "лимон", "кове\u0308р"},
			maxAttempts: 6,
			seed:        52,
			wantDictionary: map[string]struct{}{
				"арбуз": {},
				"лимон": {},
				"ковёр": {},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := StartGame(tc.dictionary, tc.maxAttempts, tc.seed)
			if err != nil {
				t.Fatalf("StartGame(%q, %d, %d) returned error: %v", tc.dictionary, tc.maxAttempts, tc.seed, err)
			}

			if tc.wantAnswer != "" && got.answer != tc.wantAnswer {
				t.Errorf("answer = %q, want %q", got.answer, tc.wantAnswer)
			}
			if _, exists := tc.wantDictionary[got.answer]; !exists {
				t.Errorf("answer = %q, want a word from %v", got.answer, tc.wantDictionary)
			}
			if !maps.Equal(got.dictionary, tc.wantDictionary) {
				t.Errorf("dictionary = %v, want %v", got.dictionary, tc.wantDictionary)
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
			if !reflect.DeepEqual(got, GameSession{}) {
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
		if !slices.Contains(dictionary, first.answer) {
			t.Errorf("answer = %q, want a word from %q", first.answer, dictionary)
		}
	})
}

func TestStartGameIndependentOfInput(t *testing.T) {
	dictionary := []string{"арбуз", "лимон"}
	wantDictionary := map[string]struct{}{"арбуз": {}, "лимон": {}}
	session, err := StartGame(dictionary, 6, 52)
	if err != nil {
		t.Fatalf("StartGame returned error: %v", err)
	}

	dictionary[0] = "банан"
	dictionary[1] = "чайка"
	if !maps.Equal(session.dictionary, wantDictionary) {
		t.Errorf("dictionary after input change = %v, want %v", session.dictionary, wantDictionary)
	}
	if _, exists := wantDictionary[session.answer]; !exists {
		t.Errorf("answer = %q, want an original dictionary word", session.answer)
	}
}
