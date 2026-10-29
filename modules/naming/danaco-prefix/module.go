// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package danacoprefix implements naming.danaco-prefix.
package danacoprefix

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.danaco-prefix",
		Title:       "Jednostka systemd dodana przez Danaco ma prefiks danaco- w nazwie.",
		Standard:    "Standard nazw Danaco (jednostki własne mają prefiks organizacji w nazwie pliku).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.ScanPath},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	name := ctx.Info.Base
	if strings.HasPrefix(name, "danaco-") {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka systemd " + name + " dodana przez Danaco nie ma prefiksu danaco-.",
		Fix:     "Przemianuj plik tak, aby zaczynał się od danaco-; jednostki serwerowe spoza Danaco pomija się przez wpis w wyjątkach manifestu.",
	}}
}

func init() { registry.Register(rule{}) }
