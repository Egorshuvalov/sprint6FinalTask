package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func checkMorse(s string) bool {
	signal := false
	for _, r := range s {
		switch r {
		case '.', '-':
			signal = true
		case ' ', '/', '\n', '\r':
		default:
			return false
		}
	}
	return signal
}

func ConvFunc(s string) (string, error) {
	convStr := checkMorse(s)
	if convStr {
		return morse.ToText(s), nil
	}
	return morse.ToMorse(s), nil
}
