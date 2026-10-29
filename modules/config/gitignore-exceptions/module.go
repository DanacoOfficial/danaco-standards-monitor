// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package gitignoreexceptions implements config.gitignore-exceptions.
package gitignoreexceptions

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var sensitivePattern = regexp.MustCompile(`(?i)(secret|password|hasło|haslo|token|private|key|klucz|credential|credentials|tajne|poufne|prywatne)`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.gitignore-exceptions",
		Title:       "Plik .gitignore nie zawiera wyjątków dla plików sekretów.",
		Standard:    "Zasada rozdziału sekretów Danaco: nie wprowadza się do historii git plików z sekretami; wiersz typu „!secret.conf” w .gitignore wymusiłby wprowadzenie takiego pliku do git.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Base != ".gitignore" {
		return nil
	}
	text, _ := ctx.Content()
	var results []module.Result
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(trimmed, "!") {
			continue
		}
		if !sensitivePattern.MatchString(trimmed) {
			continue
		}
		results = append(results, module.Result{
			Message: "Wiersz .gitignore wprowadza wyjątek dla pliku o nazwie wskazującej na sekret: " + trimmed,
			Fix:     "Usuń wyjątek; sekrety trzymaj poza drzewem git w katalogu sekretów serwera.",
			Line:    i + 1,
		})
		if len(results) == 5 {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
