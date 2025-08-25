package main

import (
	"strings"
	"unicode"
)

func CountWords(s string) int {
	fields := strings.Fields(s)
	return len(fields)
}

func CountLines(s string) int {
	if len(s) == 0 {
		return 0
	}
	return len(strings.Split(s, "\n"))
}

func CountChars(s string) int {
	return len([]rune(s))
}

func CountAll(s string) (words, lines, chars int) {
	words = CountWords(s)
	lines = CountLines(s)
	chars = CountChars(s)
	return
}

func TrimSpaces(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
}
