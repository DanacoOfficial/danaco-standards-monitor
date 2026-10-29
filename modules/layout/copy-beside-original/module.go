// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package copybesideoriginal implements layout.copy-beside-original.
package copybesideoriginal

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var copyName = regexp.MustCompile(`(?i)(\.(bak|old|orig|save|swp|tmp)$|\.bak[-_.]|\.pre[-_][a-z0-9][a-z0-9._-]*$|~$|\.~\d+~$|[-_.](kopia|copy|backup|stary|new|final|v\d+)(\.[a-z0-9]+)?$)`)

// backupPath wykrywa katalogi backup/ w ścieżce.
var backupPath = regexp.MustCompile(`(?i)(^|/)backup(/|$)`)

// allowedKnownFiles pokrywa nazwy, które wyglądają jak kopia, ale są standardowymi plikami narzędzi.
var allowedKnownFiles = map[string]bool{
	".pre-commit-config.yaml": true,
	".pre-commit-hooks.yaml":  true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "layout.copy-beside-original",
		Title:       "Plik nie jest kopią zostawioną obok oryginału; brak katalogu backup/ w drzewie projektu.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: kopie, pliki .bak i backup/ obok plików są niedozwolone; historia zmian jest w git.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	base := ctx.Info.Base
	path := ctx.Event.Object.Path
	if allowedKnownFiles[base] {
		return nil
	}
	if copyName.MatchString(base) {
		return []module.Result{{
			Message: "Plik " + base + " jest kopią obok oryginału; kopie i pliki .bak są niedozwolone.",
			Fix:     "Nie twórz kopii; poprzednia wersja jest w historii git. Istniejącą kopię usuń przez kosz.",
		}}
	}
	if backupPath.MatchString(strings.ToLower(path)) {
		return []module.Result{{
			Message: "Ścieżka " + path + " leży w katalogu backup/; katalog backup/ obok plików projektu nie jest dozwolony.",
			Fix:     "Przenieś kopię poza drzewo projektu; historia zmian jest w git.",
		}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
