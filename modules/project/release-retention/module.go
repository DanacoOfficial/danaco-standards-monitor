// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package releaseretention implements project.release-retention.
package releaseretention

import (
	"fmt"
	"path/filepath"
	"sort"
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
		ID:            "project.release-retention",
		Title:         "Element ma nie więcej wydań, niż dopuszcza retencja: 3 najnowsze, najnowsze starsze niż 7 dni, gdy trzy najnowsze są młodsze, i wskazywane przez wskaźniki.",
		Standard:      "Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 7.6; decyzja Danaco Official z 2026-12-05",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Observe,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.ScanPath}}},
		NeedsManifest: true,
	}
}

const (
	keepNewest = 3
	keepDays   = 7
)

func (rule) Check(ctx *module.Context) []module.Result {
	project, ok := projectscan.Project(ctx)
	if !ok {
		return nil
	}
	now := time.Now()
	if ctx.Probe != nil {
		now = ctx.Probe.Now()
	}
	var results []module.Result
	root := filepath.Join(project, "releases")
	for _, element := range projectscan.Entries(root) {
		if !element.IsDir() {
			continue
		}
		var ids []string
		for _, release := range projectscan.Entries(filepath.Join(root, element.Name())) {
			if release.IsDir() && projectscan.ReleaseID.MatchString(release.Name()) {
				ids = append(ids, release.Name())
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(ids)))
		keep := keptReleases(ids, pinned(project, element.Name()), now)
		var excess []string
		for _, id := range ids {
			if !keep[id] {
				excess = append(excess, id)
			}
		}
		if len(excess) > 0 {
			results = append(results, module.Result{Path: filepath.Join(root, element.Name()),
				Message: fmt.Sprintf("Element %s ma %d wydań ponad retencję: %s.", element.Name(), len(excess), strings.Join(excess, ", ")),
				Fix:     "Wykonaj sudo danaco-release prune " + element.Name() + "; retencja działa samoczynnie po build i promote."})
		}
	}
	return results
}

// keptReleases applies the retention rule of danaco-release: newest three, the newest older than keepDays when the newest
// three are all younger, and the releases pointed to by environments.
func keptReleases(ids []string, pinned map[string]bool, now time.Time) map[string]bool {
	keep := map[string]bool{}
	for id := range pinned {
		keep[id] = true
	}
	allYoung := true
	for index, id := range ids {
		if index < keepNewest {
			keep[id] = true
			if age(id, now) > keepDays*24*time.Hour {
				allYoung = false
			}
		}
	}
	if allYoung {
		for _, id := range ids[min(keepNewest, len(ids)):] {
			if age(id, now) > keepDays*24*time.Hour {
				keep[id] = true
				break
			}
		}
	}
	return keep
}

func age(id string, now time.Time) time.Duration {
	parts := projectscan.ReleaseID.FindStringSubmatch(id)
	if parts == nil {
		return 0
	}
	stamp, err := time.Parse("20060102150405", parts[1]+parts[2])
	if err != nil {
		return 0
	}
	return now.Sub(stamp)
}

// pinned returns the release names pointed to by the environments of an element.
func pinned(project, element string) map[string]bool {
	names := map[string]bool{}
	for _, stage := range []string{"staging", "production"} {
		for _, name := range []string{"current", "previous"} {
			if target, err := filepath.EvalSymlinks(filepath.Join(project, "environments", stage, element, name)); err == nil {
				names[filepath.Base(target)] = true
			}
		}
	}
	return names
}

func init() { registry.Register(rule{}) }
