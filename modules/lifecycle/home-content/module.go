// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package homecontent implements lifecycle.home-content.
package homecontent

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var allowedSubdirectory = map[string]bool{
	"files": true, ".ssh": true, "config": true, "sessions": true, "memory": true, "previews": true, "plugins": true, "skills": true,
}

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "lifecycle.home-content",
		Title:         "Zapis bezpośrednio w katalogu domowym konta jest ograniczony do znanych podkatalogów.",
		Standard:      "Zasada katalogu domowego Danaco: pliki konta leżą w `files/`, `.ssh/`, `config/`, `sessions/`, `memory/`, `previews/`, `plugins/`, `skills/`; zapis w korzeniu katalogu domowego jest naruszeniem.",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Warn,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	users := strings.TrimSuffix(ctx.Manifest.Paths.Users, "/")
	path := ctx.Event.Object.Path
	if users == "" || !strings.HasPrefix(path, users+"/") {
		return nil
	}
	parts := strings.SplitN(strings.TrimPrefix(path, users+"/"), "/", 4)
	if len(parts) < 3 {
		return nil
	}
	home := users + "/" + parts[0] + "/" + parts[1]
	relative := strings.TrimPrefix(path, home+"/")
	segments := strings.Split(relative, "/")
	firstSegment := segments[0]
	// Jeśli zapis leży bezpośrednio w korzeniu domu (jeden segment),
	// nazwa dozwolonego podkatalogu jako plik to też naruszenie.
	if len(segments) == 1 {
		return []module.Result{{
			Message: "Zapis bezpośrednio w katalogu domowym konta " + path + " poza znanymi podkatalogami.",
			Fix:     "Zapisuj w " + home + "/files/, " + home + "/config/ albo w sesji " + home + "/sessions/<projekt>/<id>/work/.",
		}}
	}
	if allowedSubdirectory[firstSegment] {
		return nil
	}
	return []module.Result{{
		Message: "Zapis w katalogu domowym konta " + path + " poza znanymi podkatalogami.",
		Fix:     "Zapisuj w " + home + "/files/, " + home + "/config/ albo w sesji " + home + "/sessions/<projekt>/<id>/work/.",
	}}
}

func init() { registry.Register(rule{}) }
