// Package configkeyform implements naming.config-key-form.
package configkeyform

import (
	"fmt"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var jsonKey = regexp.MustCompile(`"([^"\n]{2,})"\s*:`)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.config-key-form",
		Title:       "Klucze JSON w plikach konfiguracji są zapisane znakami ASCII, bez spacji i polskich znaków.",
		Standard:    "Standard nazw Danaco: klucze konfiguracji są czytelne w narzędziach wiersza poleceń; dopuszczone są litery ASCII, cyfry, znaki `_`, `-`, `.` oraz prefiks `$` (JSON Schema), bez spacji i diakrytyków.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.JSON},
		}},
	}
}

var validKey = regexp.MustCompile(`^\$?[A-Za-z0-9._-]+$`)

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	var results []module.Result
	seen := map[string]bool{}
	for _, match := range jsonKey.FindAllStringSubmatchIndex(text, -1) {
		key := text[match[2]:match[3]]
		if seen[key] || validKey.MatchString(key) {
			continue
		}
		seen[key] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Klucz konfiguracji %q zawiera znaki spoza listy (litery, cyfry, `_`, `-`, `.`, opcjonalny prefiks `$`) w wierszu %d.", key, textutil.LineOf(text, match[0])),
			Fix:     "Nadaj kluczowi nazwę z liter ASCII, cyfr i znaków `_`, `-`, `.`; nie używaj spacji ani diakrytyków.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
