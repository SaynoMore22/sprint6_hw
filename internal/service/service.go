package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var (
	ErrEmptyInput = errors.New("input is empty")
)

func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", ErrEmptyInput
	}

	if isMorse(trimmed) {
		return morseToText(trimmed)
	}

	return textToMorse(trimmed)
}

func AutoConvert(input string) (string, error) {
	return Convert(input)
}

func ConvertInput(input string) (string, error) {
	return Convert(input)
}

func isMorse(input string) bool {
	for _, r := range input {
		if r != '.' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}

func textToMorse(text string) (string, error) {
	words := strings.Fields(strings.ToUpper(text))
	if len(words) == 0 {
		return "", ErrEmptyInput
	}

	encodedWords := make([]string, 0, len(words))
	for _, word := range words {
		encodedChars := make([]string, 0, len([]rune(word)))
		for _, ch := range word {
			code := morse.RuneToMorse(ch)
			if code == "" {
				return "", fmt.Errorf("unsupported symbol: %q", string(ch))
			}
			encodedChars = append(encodedChars, code)
		}
		encodedWords = append(encodedWords, strings.Join(encodedChars, " "))
	}

	return strings.Join(encodedWords, "   "), nil
}

func morseToText(input string) (string, error) {
	words := strings.Split(input, "   ")
	decodedWords := make([]string, 0, len(words))

	for _, word := range words {
		chars := strings.Fields(word)
		if len(chars) == 0 {
			return "", fmt.Errorf("invalid morse sequence: %q", input)
		}

		decoded := make([]rune, 0, len(chars))
		for _, ch := range chars {
			r := morse.MorseToRune(ch)
			if r == 0 {
				return "", fmt.Errorf("unsupported morse code: %q", ch)
			}
			decoded = append(decoded, r)
		}
		decodedWords = append(decodedWords, string(decoded))
	}

	return strings.Join(decodedWords, " "), nil
}
