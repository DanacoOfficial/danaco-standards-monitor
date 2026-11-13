// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package releaseimmutability implements project.release-immutability.
package releaseimmutability

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var releaseFilePath = regexp.MustCompile(`/releases/[^/]+/`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "project.release-immutability",
		Title: "Pliki wydania w katalogu releases/<ident>/ nie są modyfikowane po utworzeniu.",
		Standard: "Semantic Versioning 2.0.0 (https://semver.org/spec/v2.0.0.html) sekcje 2 i 10; " +
			"konwencje OSS niemutowalności wydań: PyPI, Maven Central, npm, GitHub Releases, OCI Distribution Spec.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	if !releaseFilePath.MatchString(path) {
		return nil
	}
	action := ctx.Event.Action
	if action == event.FileWrite && ctx.Event.Object.PreviousContent == nil {
		return nil
	}
	verb := "modyfikuje"
	if action == event.FileDelete {
		verb = "usuwa"
	}
	return []module.Result{{
		Message: "Zdarzenie " + verb + " plik wydania " + path + "; wydania są niezmienne po dacie wydania.",
		Fix:     "Nie zmieniaj pliku wydania; aby wprowadzić zmianę, wypuść nowe wydanie z inkrementowaną wersją (SemVer 2.0.0).",
	}}
}

func init() { registry.Register(rule{}) }
