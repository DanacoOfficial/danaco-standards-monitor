// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package textutil provides Polish-aware text helpers used by modules.
package textutil

import (
	"strings"
	"unicode"
)

var diacritics = strings.NewReplacer(
	"ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z",
	"Ą", "A", "Ć", "C", "Ę", "E", "Ł", "L", "Ń", "N", "Ó", "O", "Ś", "S", "Ź", "Z", "Ż", "Z",
)

// Fold lowers the text and removes Polish diacritics.
func Fold(s string) string {
	return strings.ToLower(diacritics.Replace(s))
}

// Words splits text into letter sequences with their 1-based line numbers.
func Words(text string) []Word {
	var words []Word
	line := 1
	start := -1
	runes := []rune(text)
	for i, r := range runes {
		letter := unicode.IsLetter(r)
		if letter && start < 0 {
			start = i
		}
		if !letter && start >= 0 {
			words = append(words, Word{Text: string(runes[start:i]), Line: line})
			start = -1
		}
		if r == '\n' {
			line++
		}
	}
	if start >= 0 {
		words = append(words, Word{Text: string(runes[start:]), Line: line})
	}
	return words
}

type Word struct {
	Text string
	Line int
}

// NameMembers splits a technical name on separators and lower-to-upper case changes.
func NameMembers(name string) []string {
	var members []string
	var current []rune
	runes := []rune(name)
	flush := func() {
		if len(current) > 0 {
			members = append(members, strings.ToLower(string(current)))
			current = nil
		}
	}
	for i, r := range runes {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			flush()
		case unicode.IsUpper(r) && i > 0 && unicode.IsLower(runes[i-1]):
			flush()
			current = append(current, r)
		default:
			current = append(current, r)
		}
	}
	flush()
	return members
}

// LineOf returns the 1-based line number of a byte offset.
func LineOf(text string, offset int) int {
	if offset > len(text) {
		offset = len(text)
	}
	return strings.Count(text[:offset], "\n") + 1
}
