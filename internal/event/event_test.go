// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package event

import (
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	cases := []struct {
		name  string
		input string
		valid bool
	}{
		{"zapis pliku", `{"schema":"dsm.event/1","action":"file.write","actor":{"role":"agent"},"object":{"kind":"file","path":"/a/b.md","content":"x"}}`, true},
		{"polecenie", `{"schema":"dsm.event/1","action":"shell.command","object":{"kind":"command","command":"git commit -m x"},"context":{"cwd":"/a"}}`, true},
		{"nieznana wersja", `{"schema":"dsm.event/2","action":"file.write","object":{"kind":"file","path":"/a"}}`, false},
		{"nieznane pole", `{"schema":"dsm.event/1","action":"file.write","object":{"kind":"file","path":"/a"},"extra":1}`, false},
		{"ścieżka względna", `{"schema":"dsm.event/1","action":"file.write","object":{"kind":"file","path":"a/b.md"}}`, false},
		{"nieznana czynność", `{"schema":"dsm.event/1","action":"file.move","object":{"kind":"file","path":"/a"}}`, false},
		{"plik bez ścieżki", `{"schema":"dsm.event/1","action":"file.write","object":{"kind":"file"}}`, false},
		{"polecenie bez treści", `{"schema":"dsm.event/1","action":"shell.command","object":{"kind":"command"}}`, false},
		{"nieznana rola", `{"schema":"dsm.event/1","action":"file.write","actor":{"role":"root"},"object":{"kind":"file","path":"/a"}}`, false},
	}
	for _, c := range cases {
		_, err := Read(strings.NewReader(c.input))
		if (err == nil) != c.valid {
			t.Errorf("%s: oczekiwano poprawności %v, błąd: %v", c.name, c.valid, err)
		}
	}
}
