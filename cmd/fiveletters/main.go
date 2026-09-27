// Package main implements the Five Letters console game.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"
)

func main() {
	seed := flag.Int64("seed", time.Now().UnixNano(), "seed for reproducible games")
	flag.Parse()

	if err := run(os.Stdin, os.Stdout, seed); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer, seed *int64) error {
	scanner := bufio.NewScanner(in)

	initialSeed := time.Now().UnixNano()
	if seed != nil {
		initialSeed = *seed
	}
	rng := rand.New(rand.NewSource(initialSeed))

	for {
		if _, err := fmt.Fprint(out, "1. Новая игра\n2. Выйти\nВыберите пункт: "); err != nil {
			return fmt.Errorf("write menu: %w", err)
		}

		if !scanner.Scan() {
			return scanner.Err()
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			session, err := StartGame(defaultDictionary(), 6, rng.Int63())
			if err != nil {
				return fmt.Errorf("start game: %w", err)
			}

			if err := playGame(scanner, out, &session); err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}

				return fmt.Errorf("play game: %w", err)
			}
		case "2":
			return nil
		default:
			if _, err := fmt.Fprintln(out, "Некорректный пункт. Выберите заново"); err != nil {
				return fmt.Errorf("write menu error: %w", err)
			}
		}
	}
}

func playGame(scanner *bufio.Scanner, out io.Writer, session *GameSession) error {
	for session.status == StatusInProgress {
		if _, err := fmt.Fprint(out, "\nВведите слово: "); err != nil {
			return fmt.Errorf("write guess prompt: %w", err)
		}

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return err
			}

			return io.EOF
		}

		_, applyErr := ApplyGuess(session, scanner.Text())
		if applyErr != nil {
			switch {
			case errors.Is(applyErr, ErrInvalidWord):
				if _, err := fmt.Fprintln(out, "Нужно ввести слово из 5 русских букв"); err != nil {
					return fmt.Errorf("write guess error: %w", err)
				}
				continue
			case errors.Is(applyErr, ErrWordNotInDictionary):
				if _, err := fmt.Fprintln(out, "Слова нет в словаре, введите другое"); err != nil {
					return fmt.Errorf("write guess error: %w", err)
				}
				continue
			default:
				return fmt.Errorf("apply guess: %w", applyErr)
			}
		}

		for _, result := range session.history {
			if _, err := fmt.Fprintln(out, formatGuess(result)); err != nil {
				return fmt.Errorf("write guess history: %w", err)
			}
		}

		if session.status == StatusInProgress {
			if _, err := fmt.Fprintf(out, "Осталось попыток: %d\n", session.maxAttempts-session.usedAttempts); err != nil {
				return fmt.Errorf("write remaining attempts: %w", err)
			}
		}
	}

	switch session.status {
	case StatusWin:
		_, err := fmt.Fprintf(
			out,
			"Победа! Слово угадано за %d %s\n",
			session.usedAttempts,
			attemptWord(session.usedAttempts),
		)
		return err
	case StatusLose:
		_, err := fmt.Fprintf(out, "Неудача. Загаданное слово: %s\n", session.answer)
		return err
	case StatusInProgress:
		return fmt.Errorf("%w: game is still in progress", ErrInvalidSession)
	default:
		return fmt.Errorf("%w: unknown status: %s", ErrInvalidSession, session.status)
	}
}

func formatGuess(result GuessResult) string {
	var marksString strings.Builder

	for _, mark := range result.Marks {
		switch mark {
		case MarkAbsent:
			marksString.WriteString("❌")
		case MarkCorrect:
			marksString.WriteString("✅")
		case MarkMisplaced:
			marksString.WriteString("🟡")
		}
	}

	return marksString.String() + " " + result.Guess
}

func attemptWord(attempts int) string {
	lastTwoDigits := attempts % 100
	if lastTwoDigits >= 11 && lastTwoDigits <= 14 {
		return "попыток"
	}

	switch attempts % 10 {
	case 1:
		return "попытку"
	case 2, 3, 4:
		return "попытки"
	default:
		return "попыток"
	}
}
