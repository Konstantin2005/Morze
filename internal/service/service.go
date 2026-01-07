package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoConvert(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", errors.New("входные данные пусты")
	}

	// Код Морзе состоит только из точек, тире, пробелов и символов разделения
	// Проверяем, содержит ли строка только эти символы
	if isMorseCode(input) {
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil
}

// isMorseCode определяет, является ли строка кодом Морзе
func isMorseCode(s string) bool {
	morseChars := ".-/ \n\t"
	for _, char := range s {
		if !strings.ContainsRune(morseChars, char) {
			return false
		}
	}

	return true
}
