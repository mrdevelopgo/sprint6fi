package service

import (
	"log"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertByType(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}

	asText := morse.ToText(trimmed)

	if asText != "" && asText != trimmed {
		log.Printf("Morse detected: %q -> %q", trimmed, asText)
		return asText, nil
	}

	morseCode := morse.ToMorse(trimmed)
	log.Printf("Text detected: %q -> %q", trimmed, morseCode)
	return morseCode, nil
}
