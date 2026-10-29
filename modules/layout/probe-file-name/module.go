// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package probefilename implements layout.probe-file-name.
package probefilename

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var probeName = regexp.MustCompile(`^(?i)(prob(?:a|y|ny|na|ne|ką|ki|ką|owa|owy|owe|owych)|próba|próbny|próbna|próbne|próbowa|próbowy|poc|scratch|sandbox|test-ad-hoc|tmp-ad-hoc|zabawa|robocze)[-_.]`)

// kubernetesContexts to katalogi, w których „probe” jest terminem dziedzinowym (K8s, monitoring).
var kubernetesContexts = []string{
	"/probes/", "/probe/", "/healthchecks/", "/liveness/", "/readiness/",
	"blackbox", "healthcheck",
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "layout.probe-file-name",
		Title:       "Plik nie ma nazwy wskazującej na próbę albo plik tymczasowy w drzewie pracy.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: zakaz tworzenia własnych skryptów, jednorazowych testów i mini-programów poza budowanym projektem. Nazwy prób i plików tymczasowych identyfikują pliki do kosza niezależnie od miejsca.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	base := ctx.Info.Base
	if !probeName.MatchString(base) {
		return nil
	}
	lower := strings.ToLower(ctx.Event.Object.Path)
	for _, mark := range kubernetesContexts {
		if strings.Contains(lower, mark) {
			return nil
		}
	}
	return []module.Result{{
		Message: "Nazwa pliku " + base + " wskazuje na próbę albo plik tymczasowy.",
		Fix:     "Pliki prób i tymczasowe trzymaj w katalogu plików tymczasowych systemu; pliki pracy nad projektem umieszczaj w budowanym projekcie i nadawaj im nazwy opisujące funkcję.",
	}}
}

func init() { registry.Register(rule{}) }
