// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package secretincontent implements access.secret-in-content.
package secretincontent

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type pattern struct {
	id      string
	match   *regexp.Regexp
	message string
	fix     string
}

var patterns = []pattern{
	{
		id:      "token-github",
		match:   regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr|github_pat)_[A-Za-z0-9_]{20,}`),
		message: "Token GitHub w zapisywanej treści (prefiks ghp_, gho_, ghu_, ghs_, ghr_ albo github_pat_).",
		fix:     "Usuń token z pliku. Tokeny trzymaj w katalogu sekretów serwera i czytaj je ze zmiennej środowiska wskazanej w konfiguracji usługi.",
	},
	{
		id:      "token-slack",
		match:   regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`),
		message: "Token Slack w zapisywanej treści (prefiks xoxb, xoxa, xoxp, xoxr, xoxs).",
		fix:     "Usuń token z pliku i wczytaj go z sekretu serwera.",
	},
	{
		id:      "key-private-pem",
		match:   regexp.MustCompile(`-----BEGIN (RSA |EC |DSA |ED25519 |OPENSSH )?PRIVATE KEY-----`),
		message: "Prywatny klucz w formacie PEM w zapisywanej treści.",
		fix:     "Usuń klucz. Klucze prywatne trzymaj w katalogu sekretów serwera z prawami 0600.",
	},
	{
		id:      "key-aws",
		match:   regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
		message: "Klucz dostępu AWS (prefiks AKIA) w zapisywanej treści.",
		fix:     "Usuń klucz i wczytaj go z sekretu serwera.",
	},
	{
		id:      "assignment-password",
		match:   regexp.MustCompile(`(?i)(pass(word)?|secret|haslo)\s*[:=]\s*["']([^"'\s]{6,})["']`),
		message: "Przypisanie hasła albo sekretu literałem w kodzie.",
		fix:     "Usuń wartość z pliku i wczytaj ją ze zmiennej środowiska wskazanej w manifeście serwera.",
	},
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.secret-in-content",
		Title:       "Zapisywana treść nie zawiera sekretów (tokenów, kluczy prywatnych, haseł literałem).",
		Standard:    "Zasada rozdziału sekretów Danaco: sekrety wyłącznie w /etc/danaco/secrets, nigdy w repozytorium ani w kodzie.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	var results []module.Result
	for _, p := range patterns {
		for _, index := range p.match.FindAllStringIndex(text, -1) {
			token := text[index[0]:index[1]]
			if previous != "" && strings.Contains(previous, token) {
				continue
			}
			results = append(results, module.Result{
				Message: fmt.Sprintf("%s (wzór %s w wierszu %d)", p.message, p.id, textutil.LineOf(text, index[0])),
				Fix:     p.fix,
				Line:    textutil.LineOf(text, index[0]),
			})
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
