// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unittemplateform implements naming.unit-template-form.
package unittemplateform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var templateBase = regexp.MustCompile(`^(.*)@\.([a-z]+)$`)
var usesInstance = regexp.MustCompile(`%[iInNfp]`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.unit-template-form",
		Title:       "Jednostka szablonowa (nazwa zawiera @) używa w zawartości parametrów %i, %I, %n, %N, %f albo %p.",
		Standard:    "Standard jednostek systemd Danaco: jednostka szablonowa (`<nazwa>@.service`) parametryzowana jest nazwą egzemplarza; brak odwołania do nazwy egzemplarza (%i, %I, %n, %N) oznacza, że jednostka nie powinna być szablonowa.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !templateBase.MatchString(ctx.Info.Base) {
		return nil
	}
	text, _ := ctx.Content()
	if usesInstance.MatchString(text) {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka szablonowa " + ctx.Info.Base + " nie używa parametru egzemplarza (%i, %I, %n, %N, %f, %p).",
		Fix:     "Dodaj w ExecStart albo w opisie odwołanie do nazwy egzemplarza (najczęściej %i albo %I); jeżeli parametryzacja nie jest potrzebna, zmień nazwę jednostki na stałą.",
	}}
}

var _ = strings.TrimSuffix

func init() { registry.Register(rule{}) }
