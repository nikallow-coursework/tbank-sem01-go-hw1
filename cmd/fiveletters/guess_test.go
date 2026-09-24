package main

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
)

func TestEvaluateGuess(t *testing.T) {
	tests := []struct {
		name   string
		answer string
		guess  string
		want   [wordLength]LetterMark
	}{
		{
			name:   "all_correct",
			answer: "арбуз",
			guess:  "арбуз",
			want: [wordLength]LetterMark{
				MarkCorrect,
				MarkCorrect,
				MarkCorrect,
				MarkCorrect,
				MarkCorrect,
			},
		},
		{
			name:   "all_absent",
			answer: "арбуз",
			guess:  "лимон",
			want: [wordLength]LetterMark{
				MarkAbsent,
				MarkAbsent,
				MarkAbsent,
				MarkAbsent,
				MarkAbsent,
			},
		},
		{
			name:   "basic_mixed_marks",
			answer: "озеро",
			guess:  "арбуз",
			want: [wordLength]LetterMark{
				MarkAbsent,
				MarkMisplaced,
				MarkAbsent,
				MarkAbsent,
				MarkMisplaced,
			},
		},
		{
			name:   "repeated_guess_letters_use_answer_once",
			answer: "отбор",
			guess:  "около",
			want: [wordLength]LetterMark{
				MarkCorrect,
				MarkAbsent,
				MarkMisplaced,
				MarkAbsent,
				MarkAbsent,
			},
		},
		{
			name:   "repeated_answer_letters_can_be_used_separately",
			answer: "банан",
			guess:  "набна",
			want: [wordLength]LetterMark{
				MarkMisplaced,
				MarkCorrect,
				MarkMisplaced,
				MarkMisplaced,
				MarkMisplaced,
			},
		},
		{
			name:   "exact_matches_are_reserved_first",
			answer: "каска",
			guess:  "акула",
			want: [wordLength]LetterMark{
				MarkMisplaced,
				MarkMisplaced,
				MarkAbsent,
				MarkAbsent,
				MarkCorrect,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluateGuess(tc.guess, tc.answer)
			if got != tc.want {
				t.Errorf("evaluateGuess(%q, %q) = %v, want %v", tc.guess, tc.answer, got, tc.want)
			}
		})
	}
}

func TestApplyGuessNormalizesGuess(t *testing.T) {
	session, err := StartGame([]string{"арбуз"}, 6, 52)
	if err != nil {
		t.Fatalf("StartGame returned error: %v", err)
	}

	got, err := ApplyGuess(&session, " АРБУЗ ")
	if err != nil {
		t.Fatalf("ApplyGuess returned error: %v", err)
	}
	if got.Guess != "арбуз" {
		t.Errorf("Guess = %q, want %q", got.Guess, "арбуз")
	}
}

func TestApplyGuessRejectsGuess(t *testing.T) {
	tests := []struct {
		name    string
		guess   string
		wantErr error
	}{
		{
			name:    "invalid_word",
			guess:   "арб1з",
			wantErr: ErrInvalidWord,
		},
		{
			name:    "word_not_in_dictionary",
			guess:   "банан",
			wantErr: ErrWordNotInDictionary,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			session, err := StartGame([]string{"арбуз"}, 6, 52)
			if err != nil {
				t.Fatalf("StartGame returned error: %v", err)
			}

			before := session
			before.dictionary = maps.Clone(session.dictionary)
			before.history = slices.Clone(session.history)

			got, err := ApplyGuess(&session, tc.guess)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("ApplyGuess(%q) error = %v, want %v", tc.guess, err, tc.wantErr)
			}
			if got != (GuessResult{}) {
				t.Errorf("ApplyGuess(%q) result = %+v, want zero GuessResult", tc.guess, got)
			}
			if !reflect.DeepEqual(session, before) {
				t.Errorf("ApplyGuess(%q) changed session: got %+v, want %+v", tc.guess, session, before)
			}
		})
	}
}

func TestApplyGuessRejectsInvalidSession(t *testing.T) {
	empty := GameSession{}

	baseSession, err := StartGame([]string{"арбуз"}, 6, 52)
	if err != nil {
		t.Fatalf("StartGame returned error: %v", err)
	}
	winning := baseSession
	winning.status = StatusWin
	losing := baseSession
	losing.status = StatusLose

	inProgressWithoutAnswer := GameSession{
		status:      StatusInProgress,
		maxAttempts: 6,
		dictionary:  map[string]struct{}{"арбуз": {}},
	}

	tests := []struct {
		name    string
		session *GameSession
		wantErr error
	}{
		{name: "nil", session: nil, wantErr: ErrInvalidSession},
		{name: "empty_session", session: &empty, wantErr: ErrInvalidSession},
		{name: "won", session: &winning, wantErr: ErrGameFinished},
		{name: "lost", session: &losing, wantErr: ErrGameFinished},
		{name: "in_progress_without_answer", session: &inProgressWithoutAnswer, wantErr: ErrInvalidSession},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var before GameSession
			if tc.session != nil {
				before = *tc.session
				before.dictionary = maps.Clone(tc.session.dictionary)
				before.history = slices.Clone(tc.session.history)
			}

			got, err := ApplyGuess(tc.session, "арбуз")
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("ApplyGuess error = %v, want %v", err, tc.wantErr)
			}
			if got != (GuessResult{}) {
				t.Errorf("ApplyGuess result = %+v, want zero GuessResult", got)
			}
			if tc.session != nil && !reflect.DeepEqual(*tc.session, before) {
				t.Errorf("ApplyGuess changed session: got %+v, want %+v", *tc.session, before)
			}
		})
	}
}
