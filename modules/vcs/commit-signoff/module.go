// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitsignoff implements vcs.commit-signoff.
package commitsignoff

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	commitmessage "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

var (
	trailerLine     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*:\s`)
	signedOffBy     = regexp.MustCompile(`^Signed-off-by:\s`)
	signedOffByFull = regexp.MustCompile(`^Signed-off-by:\s+[^\s<>][^<>]{0,120}\s+<[^<>\s]+@[^<>\s]+>\s*$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "vcs.commit-signoff",
		Title: "Komunikat commita zawiera stopkę Signed-off-by w formie DCO 1.1.",
		Standard: "Developer Certificate of Origin 1.1 (https://developercertificate.org/); " +
			"stopka Signed-off-by: Imię Nazwisko <email> w sekcji trailerów komunikatu commita, " +
			"zgodnie z git-interpret-trailers(1).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	command := ctx.Event.Object.Command
	if commandHasSignoffFlag(command) {
		return nil
	}
	message := commitmessage.ExtractMessage(command)
	if message == "" {
		return nil
	}
	last, found := lastSignedOffBy(message)
	if !found {
		return []module.Result{{
			Message: "Komunikat commita nie zawiera stopki Signed-off-by w sekcji trailerów (DCO 1.1).",
			Fix:     "Zacommituj z flagą -s (git commit --signoff) albo dopisz jako ostatnią linię: Signed-off-by: Imię Nazwisko <email>.",
		}}
	}
	if !signedOffByFull.MatchString(last) {
		return []module.Result{{
			Message: "Stopka Signed-off-by nie spełnia formy DCO 1.1: " + last,
			Fix:     "Forma: Signed-off-by: Imię Nazwisko <email>. Imię bez znaków kontrolnych, email w nawiasach ostrych.",
		}}
	}
	return nil
}

// lastSignedOffBy zwraca ostatnią linię z sekcji trailerów komunikatu commita,
// gdy pasuje do prefiksu Signed-off-by. Trailer section to linie na końcu
// komunikatu, w formie "Nazwa-Tokena: wartość", oddzielone pustą linią od
// ciała komunikatu (git-interpret-trailers(1)).
func lastSignedOffBy(message string) (string, bool) {
	lines := strings.Split(strings.TrimRight(message, "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			return "", false
		}
		if !trailerLine.MatchString(trimmed) {
			continue
		}
		if signedOffBy.MatchString(trimmed) {
			return trimmed, true
		}
	}
	return "", false
}

func commandHasSignoffFlag(command string) bool {
	for _, token := range strings.Fields(command) {
		if token == "--signoff" || token == "-s" {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
