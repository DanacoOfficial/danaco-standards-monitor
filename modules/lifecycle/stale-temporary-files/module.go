// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package stalefiles implements lifecycle.stale-temporary-files.
package stalefiles

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/projectscan"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "lifecycle.stale-temporary-files",
		Title:         "Katalog tmp konta nie zawiera wpisów starszych niż próg, które nie są używane przez działający proces.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 8; decyzja Danaco Official z 2026-12-05 (sterylność konta)",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
		NeedsProbe:    true,
	}
}

const (
	defaultMaxAgeHours = 24
	maxWalkedFiles     = 20000
	maxFindings        = 50
)

func (rule) Check(ctx *module.Context) []module.Result {
	path := filepath.Clean(ctx.Event.Object.Path)
	if !isAccountTemporary(ctx, path) {
		return nil
	}
	maxAge := time.Duration(defaultMaxAgeHours) * time.Hour
	if hours := ctx.Manifest.ProjectStandard.TemporaryMaxAgeHours; hours > 0 {
		maxAge = time.Duration(hours) * time.Hour
	}
	open, _ := ctx.Probe.OpenPaths()
	now := ctx.Probe.Now()
	var results []module.Result
	stale := 0
	for _, entry := range projectscan.Entries(path) {
		full := filepath.Join(path, entry.Name())
		newest := newestModification(full)
		if now.Sub(newest) <= maxAge || inUse(full, open) {
			continue
		}
		stale++
		if len(results) < maxFindings {
			results = append(results, module.Result{Path: full,
				Message: fmt.Sprintf("Wpis %s w katalogu tymczasowym konta ma %d godz. bez zmian i nie jest używany przez działający proces.", entry.Name(), int(now.Sub(newest).Hours())),
				Fix:     "Usuń wpis; pliki robocze agenta po zakończeniu zadania są usuwane, wyniki leżą w katalogu projektu."})
		}
	}
	if stale > maxFindings {
		results = append(results, module.Result{Path: path, Message: fmt.Sprintf("Katalog %s ma łącznie %d nieużywanych wpisów (wypisano %d).", path, stale, maxFindings),
			Fix: "Usuń nieużywane wpisy katalogu tymczasowego."})
	}
	return results
}

// isAccountTemporary reports whether the path is <temporary zone>/<account>/tmp.
func isAccountTemporary(ctx *module.Context, path string) bool {
	for _, zone := range ctx.Manifest.WriteZones.Temporary {
		rel, err := filepath.Rel(filepath.Clean(zone), path)
		if err != nil {
			continue
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) == 2 && parts[1] == "tmp" && parts[0] != ".." {
			return true
		}
	}
	return false
}

func newestModification(root string) time.Time {
	var newest time.Time
	walked := 0
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if info, infoErr := entry.Info(); infoErr == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		if walked++; walked > maxWalkedFiles {
			return filepath.SkipAll
		}
		return nil
	})
	if newest.IsZero() {
		if info, err := os.Lstat(root); err == nil {
			return info.ModTime()
		}
	}
	return newest
}

func inUse(path string, open []string) bool {
	for _, held := range open {
		if held == path || strings.HasPrefix(held, path+"/") {
			return true
		}
	}
	return false
}

func init() { registry.Register(rule{}) }
