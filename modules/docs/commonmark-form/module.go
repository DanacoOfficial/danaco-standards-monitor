// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commonmarkform implements docs.commonmark-form.
package commonmarkform

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	atxHeader       = regexp.MustCompile(`^(#{1,6})(\s*)(\S|$)`)
	setextUnderline = regexp.MustCompile(`^(=+|-+)\s*$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "docs.commonmark-form",
		Title: "Plik Markdown spełnia reguły formy CommonMark 0.31 (nagłówek ATX, kod fence).",
		Standard: "CommonMark 0.31 (https://spec.commonmark.org/0.31/); sekcja 4.2 ATX headings " +
			"(spacja po #), 4.5 Fenced code blocks (zamknięty ciąg znaków), 4.8 Paragraphs.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	var results []module.Result
	fenceOpen := ""
	for i, line := range lines {
		if open := detectFence(line); open != "" {
			if fenceOpen == "" {
				fenceOpen = open
			} else if strings.HasPrefix(strings.TrimLeft(line, " "), fenceOpen) {
				fenceOpen = ""
			}
			continue
		}
		if fenceOpen != "" {
			continue
		}
		if m := atxHeader.FindStringSubmatch(line); m != nil {
			if m[2] == "" && m[3] != "" {
				results = append(results, module.Result{
					Message: "Nagłówek ATX w wierszu " + strconv.Itoa(i+1) + " nie ma spacji po `" + m[1] + "` — CommonMark 0.31 § 4.2.",
					Fix:     "Wstaw spację po znakach `#`: `" + m[1] + " nagłówek`.",
					Line:    i + 1,
				})
			}
			if len(m[1]) > 6 {
				results = append(results, module.Result{
					Message: "Nagłówek w wierszu " + strconv.Itoa(i+1) + " ma więcej niż 6 znaków `#` — CommonMark 0.31 § 4.2 (`######` maks.).",
					Fix:     "Zmniejsz liczbę znaków `#` do co najwyżej 6.",
					Line:    i + 1,
				})
			}
		}
	}
	if fenceOpen != "" {
		results = append(results, module.Result{
			Message: "Niezamknięty blok kodu fenced (` " + fenceOpen + " `) — CommonMark 0.31 § 4.5.",
			Fix:     "Zamknij blok tą samą liczbą znaków `" + string(fenceOpen[0]) + "` na nowej linii.",
		})
	}
	return results
}

func detectFence(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	for _, c := range []byte{'`', '~'} {
		run := 0
		for run < len(trimmed) && trimmed[run] == c {
			run++
		}
		if run >= 3 {
			return strings.Repeat(string(c), run)
		}
	}
	return ""
}

func init() { registry.Register(rule{}) }
