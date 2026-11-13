// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package configkeyform implements naming.config-key-form.
package configkeyform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const maxFindings = 5

var validKey = regexp.MustCompile(`^\$?[A-Za-z0-9._-]+$`)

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

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if strings.TrimSpace(text) == "" {
		return nil
	}
	keys := collectKeys(text)
	if len(keys) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, key := range keys {
		if seen[key.name] || validKey.MatchString(key.name) {
			continue
		}
		seen[key.name] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Klucz konfiguracji %q zawiera znaki spoza listy (litery, cyfry, `_`, `-`, `.`, opcjonalny prefiks `$`) w wierszu %d.", key.name, key.line),
			Fix:     "Nadaj kluczowi nazwę z liter ASCII, cyfr i znaków `_`, `-`, `.`; nie używaj spacji ani diakrytyków.",
			Line:    key.line,
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

type keyFinding struct {
	name string
	line int
}

// collectKeys parsuje JSON i zbiera klucze obiektów ze znanymi liniami.
// Przy błędnym JSON (np. plik częściowo zapisany) zwraca częściowe wyniki do punktu błędu.
func collectKeys(text string) []keyFinding {
	dec := json.NewDecoder(bytes.NewReader([]byte(text)))
	dec.UseNumber()
	var results []keyFinding
	expectKey := false
	for {
		pos := dec.InputOffset()
		token, err := dec.Token()
		if err != nil {
			return results
		}
		switch value := token.(type) {
		case json.Delim:
			switch value {
			case '{':
				expectKey = true
			case '}':
				expectKey = true
			default:
				expectKey = false
			}
		case string:
			if expectKey {
				results = append(results, keyFinding{name: value, line: lineOf(text, int(pos))})
				expectKey = false
			} else {
				expectKey = true
			}
		default:
			expectKey = true
		}
	}
}

func lineOf(text string, offset int) int {
	if offset < 0 {
		offset = 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	return 1 + strings.Count(text[:offset], "\n")
}

func init() { registry.Register(rule{}) }
