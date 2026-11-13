// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unithardeningminimum implements runtime.unit-hardening-minimum.
package unithardeningminimum

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var serviceSection = regexp.MustCompile(`(?m)^\[Service\]`)

var hardeningKeys = []string{
	"ProtectSystem", "ProtectHome", "PrivateTmp", "PrivateDevices", "NoNewPrivileges",
	"ProtectKernelModules", "ProtectKernelTunables", "ProtectControlGroups", "RestrictAddressFamilies",
	"CapabilityBoundingSet",
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "runtime.unit-hardening-minimum",
		Title:       "Jednostka systemd z sekcją [Service] zawiera co najmniej jedną opcję hardeningu.",
		Standard:    "Standard jednostek systemd Danaco: usługa produkcyjna ustawia co najmniej jedną z opcji hardeningu (systemd.exec(5)).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Ext != "service" {
		return nil
	}
	text, _ := ctx.Content()
	if !serviceSection.MatchString(text) {
		return nil
	}
	for _, key := range hardeningKeys {
		if strings.Contains(text, "\n"+key+"=") || strings.HasPrefix(text, key+"=") {
			return nil
		}
	}
	return []module.Result{{
		Message: "Jednostka usługi nie ustawia żadnej opcji hardeningu z zestawu minimalnego.",
		Fix:     "Dodaj do sekcji [Service] co najmniej jedną z opcji: " + strings.Join(hardeningKeys, ", ") + ".",
	}}
}

func init() { registry.Register(rule{}) }
