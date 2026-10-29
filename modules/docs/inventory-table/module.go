// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package inventorytable implements docs.inventory-table.
package inventorytable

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
	inventoryHeader = regexp.MustCompile(`(?mi)^##\s+Wykaz\s*$`)
	nextSection     = regexp.MustCompile(`(?m)^#{1,2}\s`)
	tableHeader     = regexp.MustCompile(`(?mi)^\|\s*Plik(/[Kk]atalog)?\s*\|\s*Rola\s*\|\s*Kto\s*tworzy\s*\|\s*Trwa(ł|l)y\s*\|`)
	minimumColumns  = 4
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.inventory-table",
		Title:       "README.md z sekcją Wykaz zawiera tabelę Plik, Rola, Kto tworzy, Trwały.",
		Standard:    "Standard README Danaco: sekcja Wykaz katalogu zawiera tabelę kolumn Plik/katalog, Rola, Kto tworzy, Trwały.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Base != "README.md" {
		return nil
	}
	text, _ := ctx.Content()
	section := inventorySection(text)
	if section == "" {
		return nil
	}
	for _, header := range tableHeader.FindAllString(section, -1) {
		if strings.Count(header, "|") >= minimumColumns+1 {
			return nil
		}
	}
	return []module.Result{{
		Message: "README.md zawiera sekcję Wykaz, ale bez tabeli kolumn „Plik/katalog | Rola | Kto tworzy | Trwały”.",
		Fix:     "Wstaw tabelę: `| Plik/katalog | Rola | Kto tworzy | Trwały |` z wierszem rozdzielającym `|---|---|---|---|` i wierszami z każdym plikiem i katalogiem.",
	}}
}

// inventorySection zwraca fragment README między nagłówkiem `## Wykaz` a kolejnym nagłówkiem;
// pusty string gdy nagłówka Wykaz brak.
func inventorySection(text string) string {
	loc := inventoryHeader.FindStringIndex(text)
	if loc == nil {
		return ""
	}
	rest := text[loc[1]:]
	next := nextSection.FindStringIndex(rest)
	if next == nil {
		return rest
	}
	return rest[:next[0]]
}

func init() { registry.Register(rule{}) }
