package main

import (
	"errors"
	"slices"
	"testing"
)

func TestDefaultDictionary(t *testing.T) {
	t.Run("minimum_size", func(t *testing.T) {
		dictionary := defaultDictionary()
		if len(dictionary) < 50 {
			t.Errorf("defaultDictionary() has %d words, want at least 50", len(dictionary))
		}
	})

	t.Run("valid_words", func(t *testing.T) {
		if _, err := normalizeDictionary(defaultDictionary()); err != nil {
			t.Errorf("defaultDictionary() is invalid: %v", err)
		}
	})
}

func TestNormalizeDictionary(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "single_word",
			input: []string{"арбуз"},
			want:  []string{"арбуз"},
		},
		{
			name:  "preserves_order",
			input: []string{"лимон", "арбуз", "банан"},
			want:  []string{"лимон", "арбуз", "банан"},
		},
		{
			name:  "combined_normalization",
			input: []string{" АрБуЗ ", "КОВЕ\u0308Р", "чаИ\u0306КА"},
			want:  []string{"арбуз", "ковёр", "чайка"},
		},
		{
			name:  "distinct_e_and_yo",
			input: []string{"ковер", "ковёр"},
			want:  []string{"ковер", "ковёр"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeDictionary(tc.input)
			if err != nil {
				t.Fatalf("normalizeDictionary(%q) returned error: %v", tc.input, err)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("normalizeDictionary(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalizeDictionaryInvalid(t *testing.T) {
	tests := []struct {
		name        string
		input       []string
		wantErr     error
		wantWordErr bool
	}{
		{
			name:    "nil_dictionary",
			input:   nil,
			wantErr: ErrEmptyDictionary,
		},
		{
			name:    "empty_dictionary",
			input:   []string{},
			wantErr: ErrEmptyDictionary,
		},
		{
			name:        "empty_word",
			input:       []string{""},
			wantErr:     ErrInvalidDictionary,
			wantWordErr: true,
		},
		{
			name:        "invalid_word_after_valid",
			input:       []string{" АрБуЗ ", "арб1з"},
			wantErr:     ErrInvalidDictionary,
			wantWordErr: true,
		},
		{
			name:    "duplicate_word",
			input:   []string{"арбуз", "лимон", "арбуз"},
			wantErr: ErrInvalidDictionary,
		},
		{
			name:    "duplicate_after_normalization",
			input:   []string{"арбуз", " АрБуЗ "},
			wantErr: ErrInvalidDictionary,
		},
		{
			name:    "duplicate_after_decomposed_yo",
			input:   []string{"ковёр", "кове\u0308р"},
			wantErr: ErrInvalidDictionary,
		},
		{
			name:    "duplicate_after_decomposed_short_i",
			input:   []string{"чайка", "чаи\u0306ка"},
			wantErr: ErrInvalidDictionary,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeDictionary(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("normalizeDictionary(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if gotWordErr := errors.Is(err, ErrInvalidWord); gotWordErr != tc.wantWordErr {
				t.Errorf("normalizeDictionary(%q) wraps ErrInvalidWord = %t, want %t", tc.input, gotWordErr, tc.wantWordErr)
			}
			if got != nil {
				t.Errorf("normalizeDictionary(%q) = %q, want nil", tc.input, got)
			}
		})
	}
}

func TestNormalizeDictionaryPreservesInput(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		wantErr error
	}{
		{
			name:    "success",
			input:   []string{" АрБуЗ ", "лимон"},
			wantErr: nil,
		},
		{
			name:    "error_after_valid_word",
			input:   []string{" АрБуЗ ", "арб1з"},
			wantErr: ErrInvalidDictionary,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := slices.Clone(tc.input)
			_, err := normalizeDictionary(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("normalizeDictionary(%q) error = %v, want %v", original, err, tc.wantErr)
			}

			if !slices.Equal(tc.input, original) {
				t.Errorf("normalizeDictionary changed input: got %q, want %q", tc.input, original)
			}
		})
	}
}
