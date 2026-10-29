// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package unauthorizedwrite implements access.unauthorized-write.
package unauthorizedwrite

import (
	"path"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/manifest"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "access.unauthorized-write",
		Title:         "Agent zapisuje plik w miejscu dozwolonym (projekt, repozytorium konfiguracji, katalog pracy sesji, katalog tymczasowy).",
		Standard:      "Zasada miejsc zapisu Danaco (write_zones manifestu). Pole project_roots zbiera katalogi projektów; config_repo to repozytorium konfiguracji; session_work (wzorzec) wyznacza katalog pracy sesji; temporary — katalogi plików tymczasowych.",
		Severity:      verdict.Error,
		DefaultMode:   verdict.Block,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	raw := ctx.Event.Object.Path
	if raw == "" {
		return nil
	}
	clean := path.Clean(raw)
	if inside(clean, allowedRoots(ctx.Manifest)) || matchesPattern(clean, ctx.Manifest.WriteZones.SessionWork) {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zapis pliku " + raw + " poza miejscami dozwolonymi (poza projektami, repozytorium konfiguracji, katalogiem pracy sesji i katalogami tymczasowymi).",
		Fix:     "Zapisuj w katalogu budowanego projektu, w repozytorium konfiguracji, w katalogu pracy sesji albo w katalogu plików tymczasowych.",
	}}
}

func allowedRoots(m *manifest.Manifest) []string {
	roots := append([]string{}, m.WriteZones.ProjectRoots...)
	roots = append(roots, m.WriteZones.Temporary...)
	if m.Paths.ConfigRepo != "" {
		roots = append(roots, m.Paths.ConfigRepo)
	}
	return roots
}

func inside(cleanPath string, roots []string) bool {
	for _, root := range roots {
		if root == "" {
			continue
		}
		rootClean := path.Clean(strings.TrimSuffix(root, "/"))
		if cleanPath == rootClean || strings.HasPrefix(cleanPath, rootClean+"/") {
			return true
		}
	}
	return false
}

// matchesPattern obsługuje wzorzec katalogu pracy sesji (segment * = jeden poziom nazwy);
// działa na ścieżce już skanonikalizowanej path.Clean.
func matchesPattern(cleanPath, pattern string) bool {
	if pattern == "" {
		return false
	}
	patternParts := strings.Split(strings.TrimPrefix(path.Clean(pattern), "/"), "/")
	pathParts := strings.Split(strings.TrimPrefix(cleanPath, "/"), "/")
	if len(pathParts) < len(patternParts) {
		return false
	}
	for i, part := range patternParts {
		if part == "*" {
			continue
		}
		if pathParts[i] != part {
			return false
		}
	}
	return true
}

func init() { registry.Register(rule{}) }
