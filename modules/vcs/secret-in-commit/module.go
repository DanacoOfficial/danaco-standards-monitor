// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package secretincommit implements vcs.secret-in-commit.
package secretincommit

import (
	"fmt"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	vcs "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

type pattern struct {
	id      string
	match   *regexp.Regexp
	message string
}

var patterns = []pattern{
	{"token-github", regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr|github_pat)_[A-Za-z0-9_]{20,}`), "token GitHub"},
	{"token-slack", regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`), "token Slack"},
	{"key-aws", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "klucz dostępu AWS"},
	{"key-private-pem", regexp.MustCompile(`-----BEGIN (RSA |EC |DSA |ED25519 |OPENSSH |ENCRYPTED |)PRIVATE KEY(?: BLOCK)?-----`), "prywatny klucz PEM"},
	{"key-pgp-private", regexp.MustCompile(`-----BEGIN PGP PRIVATE KEY BLOCK-----`), "prywatny klucz PGP"},
	{"key-ssh-encrypted", regexp.MustCompile(`-----BEGIN ENCRYPTED PRIVATE KEY-----`), "zaszyfrowany klucz PKCS#8"},
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.secret-in-commit",
		Title:       "Komunikat commita nie zawiera sekretów (tokenów, kluczy, haseł).",
		Standard:    "Zasada rozdziału sekretów Danaco: sekrety wyłącznie w katalogu sekretów serwera, nigdy w historii git.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	message := vcs.ExtractMessage(ctx.Event.Object.Command)
	if message == "" {
		return nil
	}
	var results []module.Result
	seen := map[string]bool{}
	for _, p := range patterns {
		if seen[p.id] || p.match.FindString(message) == "" {
			continue
		}
		seen[p.id] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Komunikat commita zawiera sekret (%s, wzór %s).", p.message, p.id),
			Fix:     "Unieważnij sekret, usuń go z komunikatu commita i nie wprowadzaj zmiany. Sekrety trzymaj w katalogu sekretów serwera.",
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
