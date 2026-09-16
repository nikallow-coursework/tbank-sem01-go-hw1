package main

import (
	"errors"
	"fmt"
)

var (
	ErrEmptyDictionary   = errors.New("empty dictionary")
	ErrInvalidDictionary = errors.New("invalid dictionary")
)

func defaultDictionary() []string {
	return []string{
		// Nature
		"ветер", "волна", "берег", "трава", "сосна", "гроза", "дождь",
		"ручей", "скала", "туман", "земля", "песок", "ягода", "океан",

		// Food
		"булка", "батон", "сахар", "масло", "банан", "арбуз", "груша",
		"слива", "вишня", "лимон", "перец", "салат", "пирог", "кефир",

		// Home
		"диван", "полка", "лампа", "ковёр", "дверь", "ведро", "веник",
		"ванна", "чашка", "вилка", "ложка", "миска", "щётка",

		// City and transport
		"вагон", "метро", "такси", "поезд", "шоссе", "улица", "театр",
		"рынок", "завод", "гараж", "отель", "музей", "почта",

		// Animals
		"акула", "баран", "ворон", "дятел", "белка", "кошка", "зебра",
		"панда", "выдра", "чайка", "пчёлы", "комар", "олень",
	}
}

func normalizeDictionary(dictionary []string) ([]string, error) {
	if len(dictionary) == 0 {
		return nil, ErrEmptyDictionary
	}

	normalized := make([]string, 0, len(dictionary))
	seen := make(map[string]int, len(dictionary))

	for i, word := range dictionary {
		normalizedWord, err := normalizeWord(word)
		if err != nil {
			return nil, fmt.Errorf("%w: dictionary[%d]: %w", ErrInvalidDictionary, i, err)
		}

		if previous, exists := seen[normalizedWord]; exists {
			return nil, fmt.Errorf(
				"%w: duplicate word %q at indices %d and %d",
				ErrInvalidDictionary, normalizedWord, previous, i,
			)
		}

		seen[normalizedWord] = i
		normalized = append(normalized, normalizedWord)
	}

	return normalized, nil
}
