// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cachecontent implements lifecycle.cache-content.
package cachecontent

import (
	"path"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "lifecycle.cache-content",
		Title:         "Zapis w katalogu pamięci podręcznej odbywa się wyłącznie w podkatalogu konta pod accounts/<konto>.",
		Standard:      "Zasada katalogu pamięci podręcznej Danaco: pliki pamięci podręcznej należą do konta i leżą w jego podkatalogu `accounts/<konto>/`; zapis w korzeniu katalogu pamięci podręcznej jest naruszeniem.",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Warn,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	cache := strings.TrimSuffix(ctx.Manifest.Paths.Cache, "/")
	raw := ctx.Event.Object.Path
	if cache == "" || raw == "" {
		return nil
	}
	clean := path.Clean(raw)
	if !strings.HasPrefix(clean, cache+"/") {
		return nil
	}
	remainder := strings.TrimPrefix(clean, cache+"/")
	if remainder == "" {
		return nil
	}
	segments := strings.Split(remainder, "/")
	if segments[0] == "accounts" && len(segments) >= 3 && segments[1] != "" {
		return nil
	}
	return []module.Result{{
		Message: "Zapis w katalogu pamięci podręcznej " + raw + " poza podkatalogiem accounts/<konto>/.",
		Fix:     "Zapisuj pliki pamięci podręcznej w " + cache + "/accounts/<konto>/<narzędzie>/.",
	}}
}

func init() { registry.Register(rule{}) }
