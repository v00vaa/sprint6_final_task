package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(content string) bool {
	content = strings.TrimSpace(content)

	for _, r := range content {
		switch r {
		case '.', '-', ' ':
			continue
		default:
			return false
		}
	}

	return true
}

func Convert(data string) string {
	if isMorse(data) {
		return morse.ToText(data)
	}
	return morse.ToMorse(data)
}
