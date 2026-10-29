// Package shellstrictmode implements code-text.shell-strict-mode.
package shellstrictmode

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var strictMode = regexp.MustCompile(`(?m)^set\s+-[a-z]*e[a-z]*u`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.shell-strict-mode",
		Title:       "Skrypt powłoki ustawia tryb ścisły (set -eu).",
		Standard:    "Konwencja Danaco dla skryptów powłoki: `set -eu` (albo `set -euo pipefail`) kończy skrypt przy pierwszym błędzie i wykrywa niezainicjowane zmienne.",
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
	if strictMode.MatchString(text) {
		return nil
	}
	return []module.Result{{
		Message: "Skrypt powłoki " + ctx.Info.Base + " nie ustawia trybu ścisłego (set -eu).",
		Fix:     "Dodaj po shebangu linię: `set -eu` (albo `set -euo pipefail` dla bash); skrypt będzie się przerywał przy pierwszym błędzie i wykrywał niezainicjowane zmienne.",
	}}
}

func init() { registry.Register(rule{}) }
