// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitmessageform implements vcs.commit-message-form.
package commitmessageform

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// Pierwsza linia zgodna z Conventional Commits 1.0.0 i limitem 72 znaków z wyjątkiem commitów scalenia i cofnięcia.
var (
	header = regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9][a-z0-9-]*\))?!?: [^ ].*[^\. ]$`)
	merge  = regexp.MustCompile(`^Merge (branch|remote-tracking branch|tag|pull request) `)
	revert = regexp.MustCompile(`^Revert `)
)

const subjectLimit = 72

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.commit-message-form",
		Title:       "Pierwsza linia komunikatu commita ma formę Conventional Commits i do 72 znaków.",
		Standard:    "Conventional Commits 1.0.0 (standard commitów Danaco; dziennik zmian prowadzi git-cliff).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	message := ExtractMessage(ctx.Event.Object.Command)
	if message == "" {
		return nil
	}
	subject := strings.SplitN(message, "\n", 2)[0]
	if merge.MatchString(subject) || revert.MatchString(subject) {
		return nil
	}
	var results []module.Result
	if !header.MatchString(subject) {
		results = append(results, module.Result{
			Message: "Pierwsza linia komunikatu commita nie ma formy Conventional Commits: " + quoteOne(subject) + ".",
			Fix:     "Zapisz pierwszą linię jako „<typ>(<zakres>): <opis>” z typem feat, fix, docs, style, refactor, perf, test, build, ci, chore albo revert; opis w trybie rozkazującym, bez kropki na końcu.",
		})
	}
	if length := len([]rune(subject)); length > subjectLimit {
		results = append(results, module.Result{
			Message: fmt.Sprintf("Pierwsza linia komunikatu commita ma %d znaków (limit %d).", length, subjectLimit),
			Fix:     "Skróć opis albo przenieś szczegóły do ciała komunikatu commita.",
		})
	}
	return results
}

var messagePattern = regexp.MustCompile(`-m\s*(?:'((?:[^']|'')*)'|"([^"\\]*(?:\\.[^"\\]*)*)"|(\S+))`)

// ExtractMessage łączy pierwsze -m <tytuł> z opcjonalnym -m <ciało> i rozpoznaje cytowanie powłoki (bash).
func ExtractMessage(command string) string {
	position := strings.Index(command, " commit")
	if position < 0 {
		return ""
	}
	matches := messagePattern.FindAllStringSubmatch(command[position:], -1)
	if len(matches) == 0 {
		return ""
	}
	var parts []string
	for _, match := range matches {
		switch {
		case match[1] != "":
			parts = append(parts, strings.ReplaceAll(match[1], "''", "'"))
		case match[2] != "":
			parts = append(parts, unescapeDouble(match[2]))
		case match[3] != "":
			parts = append(parts, match[3])
		}
	}
	return strings.Join(parts, "\n\n")
}

func unescapeDouble(s string) string {
	var builder strings.Builder
	escape := false
	for _, r := range s {
		switch {
		case escape:
			builder.WriteRune(r)
			escape = false
		case r == '\\':
			escape = true
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func quoteOne(s string) string {
	if len([]rune(s)) > 60 {
		s = string([]rune(s)[:60]) + "…"
	}
	return "„" + s + "”"
}

func init() { registry.Register(rule{}) }
