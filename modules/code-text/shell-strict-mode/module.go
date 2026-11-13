// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package shellstrictmode implements code-text.shell-strict-mode.
package shellstrictmode

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	// Krótkie flagi w jednym `set` z dowolnej kolejności: -eu, -ue, -euo, -Eeuo, -euxo itd.
	shortFlags = regexp.MustCompile(`(?m)^\s*set\s+-([A-Za-z]+)(?:\s|$)`)
	// Osobne wywołania `set -o errexit` / `set -o nounset`.
	errexitOption = regexp.MustCompile(`(?m)^\s*set\s+-o\s+errexit\b`)
	nounsetOption = regexp.MustCompile(`(?m)^\s*set\s+-o\s+nounset\b`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.shell-strict-mode",
		Title:       "Skrypt powłoki ustawia tryb ścisły (set -eu).",
		Standard:    "Konwencja Danaco dla skryptów powłoki: `set -eu` (albo `set -euo pipefail` lub `set -Eeuo pipefail`) kończy skrypt przy pierwszym błędzie i wykrywa niezainicjowane zmienne.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite},
			FileTypes: []classify.FileType{classify.Shell},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Object.PreviousContent != nil {
		return nil
	}
	text, _ := ctx.Content()
	if hasStrictMode(text) {
		return nil
	}
	return []module.Result{{
		Message: "Skrypt powłoki " + ctx.Info.Base + " nie ustawia trybu ścisłego (set -eu).",
		Fix:     "Dodaj po shebangu linię: `set -eu` (albo `set -euo pipefail`, `set -Eeuo pipefail`); skrypt będzie się przerywał przy pierwszym błędzie i wykrywał niezainicjowane zmienne.",
	}}
}

// hasStrictMode akceptuje dowolną kombinację -e i -u w jednej fladze krótkiej
// albo osobne `set -o errexit` i `set -o nounset`.
func hasStrictMode(text string) bool {
	for _, match := range shortFlags.FindAllStringSubmatch(text, -1) {
		flags := match[1]
		if strings.ContainsRune(flags, 'e') && strings.ContainsRune(flags, 'u') {
			return true
		}
	}
	return errexitOption.MatchString(text) && nounsetOption.MatchString(text)
}

func init() { registry.Register(rule{}) }
