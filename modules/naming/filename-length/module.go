// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package filenamelength implements naming.filename-length.
package filenamelength

import (
	"fmt"
	"unicode/utf8"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const limit = 64

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.filename-length",
		Title:       "Nazwa pliku ma najwyżej 64 znaki.",
		Standard:    "Standard nazw Danaco: nazwy techniczne są czytelne w narzędziach wiersza poleceń; limit 64 znaki wynika z ergonomii listowania katalogów.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	length := utf8.RuneCountInString(ctx.Info.Base)
	if length <= limit {
		return nil
	}
	return []module.Result{{
		Message: fmt.Sprintf("Nazwa pliku %s ma %d znaków (limit %d).", ctx.Info.Base, length, limit),
		Fix:     "Skróć nazwę; człony opisowe przenieś do nagłówka pliku albo do katalogu pośredniego.",
	}}
}

func init() { registry.Register(rule{}) }
