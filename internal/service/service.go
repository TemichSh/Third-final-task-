package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyData = errors.New("file contains no data")

func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)

	if data == "" {
		return "", ErrEmptyData
	}

	if isMorse(data) {
		return morse.ToText(data), nil
	}

	return morse.ToMorse(data), nil
}

func AutoDetect(data string) (string, error) {
	return Convert(data)
}

func isMorse(data string) bool {
	withoutMorseSymbols := strings.Trim(
		data,
		".- \t\r\n",
	)

	return withoutMorseSymbols == "" &&
		strings.ContainsAny(data, ".-")
}
