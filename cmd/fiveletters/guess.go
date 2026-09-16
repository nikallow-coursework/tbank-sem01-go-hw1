package main

// GuessResult represents the result of one accepted guess.
type GuessResult struct{}

// ApplyGuess validates and applies a guess to the session.
func ApplyGuess(session *GameSession, guess string) (GuessResult, error) {
	_, _ = session, guess
	panic("not implemented")
}
