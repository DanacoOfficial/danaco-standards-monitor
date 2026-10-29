// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package releasedirectoryform implements project.release-directory-form.
package releasedirectoryform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var directoryName = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "project.release-directory-form",
		Title:       "Katalog wydania ma nazwę RRRR-MM-DD-wersja.",
		Standard:    "Standard projektów Danaco: wydania leżą w katalogach `environments/<etap>/releases/<data>-<wersja>` o nazwie w formacie `RRRR-MM-DD-MAJOR.MINOR.PATCH[-SUFIKS]`.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	path := ctx.Event.Object.Path
	index := strings.Index(path, "/releases/")
	if index < 0 {
		return nil
	}
	rest := path[index+len("/releases/"):]
	if rest == "" {
		return nil
	}
	firstSegment := rest
	if slash := strings.Index(firstSegment, "/"); slash >= 0 {
		firstSegment = firstSegment[:slash]
	}
	if directoryName.MatchString(firstSegment) {
		return nil
	}
	return []module.Result{{
		Message: "Katalog wydania " + firstSegment + " nie ma formy RRRR-MM-DD-MAJOR.MINOR.PATCH.",
		Fix:     "Nadaj katalogowi wydania nazwę np. 2026-10-29-1.0.0; sufiks (np. -rc1) jest dopuszczony po wersji.",
	}}
}

func init() { registry.Register(rule{}) }
