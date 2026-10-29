// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package textutil

import (
	"reflect"
	"testing"
)

func TestFold(t *testing.T) {
	if got := Fold("Zażółć Gęślą JAŹŃ"); got != "zazolc gesla jazn" {
		t.Errorf("Fold: %q", got)
	}
}

func TestNameMembers(t *testing.T) {
	cases := map[string][]string{
		"engine_loader":      {"engine", "loader"},
		"searchServiceV2":    {"search", "service", "v2"},
		"bridge-server.conf": {"bridge", "server", "conf"},
	}
	for name, want := range cases {
		if got := NameMembers(name); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, oczekiwano %v", name, got, want)
		}
	}
}

func TestWordsAndLines(t *testing.T) {
	words := Words("Ala ma\nkota, psa")
	if len(words) != 4 || words[2].Text != "kota" || words[2].Line != 2 {
		t.Errorf("Words: %+v", words)
	}
	if LineOf("a\nb\nc", 4) != 3 {
		t.Error("LineOf")
	}
}
