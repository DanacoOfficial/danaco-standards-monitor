// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package glossaryconsistency implements docs.glossary-consistency.
package glossaryconsistency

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
	glossaryName = regexp.MustCompile(`(?i)(glossary|slownik|slownik-pojec|glossary-entries)\.md$`)
	termHeader   = regexp.MustCompile(`^(?:##{1,2}\s+|-\s+\*\*)([^\n*]+?)(?:\*\*)?\s*(?:$|\s[—–-]\s)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "docs.glossary-consistency",
		Title: "Słownik pojęć ma unikalne i jednoznaczne wpisy.",
		Standard: "ISO/IEC/IEEE 29148:2018 Systems and software engineering — Life cycle processes — " +
			"Requirements engineering, rozdział 5.2.5 Glossary / Vocabulary: każdy termin ma unikalną definicję.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !glossaryName.MatchString(ctx.Info.Base) {
		return nil
	}
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	terms := map[string]int{}
	var results []module.Result
	for i, line := range strings.Split(text, "\n") {
		m := termHeader.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(m[1]))
		if prev, dup := terms[key]; dup {
			results = append(results, module.Result{
				Message: "Słownik zawiera duplikat terminu `" + strings.TrimSpace(m[1]) + "` w wierszach " + strconv.Itoa(prev) + " i " + strconv.Itoa(i+1) + ".",
				Fix:     "Scal dwa wpisy w jeden z jedną definicją albo rozróżnij nazwy — ISO/IEC 29148 wymaga unikalnej definicji na termin.",
				Line:    i + 1,
			})
			continue
		}
		terms[key] = i + 1
	}
	return results
}

func init() { registry.Register(rule{}) }
