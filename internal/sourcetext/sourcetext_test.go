// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package sourcetext

import (
	"testing"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
)

func TestComments(t *testing.T) {
	cases := []struct {
		name  string
		ft    classify.FileType
		src   string
		texts []string
	}{
		{"go: wiersze łączone, adres w napisie pomijany", classify.Go,
			"package a\n\n// pierwszy\n// drugi\nvar u = \"https://example.org\" // trzeci\n/* blok */\n",
			[]string{"pierwszy drugi trzeci", "blok"}},
		{"python: docstring nie jest komentarzem, # w napisie pomijany", classify.Python,
			"#!/usr/bin/env python3\n\"\"\"opis # nie\"\"\"\nx = '#1'  # uwaga\n",
			[]string{"uwaga"}},
		{"powłoka: # w środku słowa nie zaczyna komentarza", classify.Shell,
			"#!/bin/sh\necho a#b\n# komentarz\n",
			[]string{"komentarz"}},
	}
	for _, c := range cases {
		got := Comments(c.ft, c.src)
		if len(got) != len(c.texts) {
			t.Errorf("%s: %+v", c.name, got)
			continue
		}
		for i, text := range c.texts {
			if got[i].Text != text {
				t.Errorf("%s: komentarz %d = %q, oczekiwano %q", c.name, i, got[i].Text, text)
			}
		}
	}
	if Supported(classify.Markdown) || Comments(classify.Markdown, "# nagłówek") != nil {
		t.Error("Markdown nie ma komentarzy kodu")
	}
}
