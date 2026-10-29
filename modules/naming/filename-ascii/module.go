// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package filenameascii implements naming.filename-ascii.
package filenameascii

import (
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.filename-ascii",
		Title:       "Nazwa pliku zapisana jest wyłącznie znakami ASCII.",
		Standard:    "Standard nazw Danaco: nazwy techniczne są ASCII (narzędzia wiersza poleceń, dowiązania między serwerami, repozytorium git).",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	for _, r := range ctx.Info.Base {
		if r > 0x7F {
			return []module.Result{{
				Message: "Nazwa pliku " + ctx.Info.Base + " zawiera znak spoza ASCII.",
				Fix:     "Zastąp znaki diakrytyczne i inne znaki spoza ASCII odpowiednikami ASCII; nazwy techniczne są po angielsku bez diakrytyków.",
			}}
		}
	}
	return nil
}

func init() { registry.Register(rule{}) }
