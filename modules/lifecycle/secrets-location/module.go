// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package secretslocation implements lifecycle.secrets-location.
package secretslocation

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var secretsFileNames = []string{"secrets", "secret", "credentials", "credential", "password", "haslo", "token", "api-key", "api_key", "private-key", "private_key"}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "lifecycle.secrets-location",
		Title:         "Pliki z nazwą wskazującą na sekret leżą tylko w katalogu sekretów serwera.",
		Standard:      "Zasada rozdziału sekretów Danaco: pliki z nazwą sekretu zapisuje się wyłącznie w `paths.secrets` z manifestu.",
		Severity:      verdict.Error,
		DefaultMode:   verdict.Warn,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	name := strings.ToLower(ctx.Info.Base)
	hit := false
	for _, needle := range secretsFileNames {
		if strings.Contains(name, needle) {
			hit = true
			break
		}
	}
	if !hit {
		return nil
	}
	secrets := strings.TrimSuffix(ctx.Manifest.Paths.Secrets, "/")
	path := ctx.Event.Object.Path
	if secrets != "" && strings.HasPrefix(path, secrets+"/") {
		return nil
	}
	return []module.Result{{
		Message: "Plik " + ctx.Info.Base + " z nazwą wskazującą na sekret jest zapisany poza katalogiem sekretów serwera.",
		Fix:     "Zapisz plik w " + secrets + "/<projekt>/<etap>/<plik>; zawartość pliku nie jest w repozytorium.",
	}}
}

func init() { registry.Register(rule{}) }
