// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package selfmadebackup implements layout.self-made-backup.
package selfmadebackup

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	backupDirectory = regexp.MustCompile(`(?i)^(backup|backups|kopia|kopie|kopia-zapasowa|kopie-zapasowe|snapshot|snapshots)$`)
	backupArchive   = regexp.MustCompile(`(?i)(backup|kopia|kopie|snapshot).*\.(tar|tgz|tar\.gz|tar\.zst|tar\.xz|zip|7z|rar)$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "layout.self-made-backup",
		Title:       "Agent nie tworzy własnych kopii zapasowych (katalogów backup/, archiwów kopii).",
		Standard:    "Decyzja Danaco Official z 29.10.2026: kopie i backup/ obok plików są niedozwolone; kopie zapasowe wykonuje system kopii serwera, historia zmian jest w git.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	segments := strings.Split(strings.Trim(ctx.Info.Path, "/"), "/")
	for i, segment := range segments {
		if backupDirectory.MatchString(segment) {
			return []module.Result{{
				Message: "Ścieżka " + ctx.Info.Path + " przechodzi przez katalog kopii zapasowej (" + segment + "); własne kopie zapasowe są niedozwolone.",
				Fix:     "Nie twórz katalogów kopii; poprzednie wersje są w git, a kopie serwera wykonuje system kopii. Katalog " + strings.Join(segments[:i+1], "/") + " usuń przez kosz.",
			}}
		}
	}
	if backupArchive.MatchString(ctx.Info.Base) {
		return []module.Result{{
			Message: "Plik " + ctx.Info.Base + " jest archiwum kopii zapasowej wykonanej samodzielnie.",
			Fix:     "Nie twórz archiwów kopii; kopie wykonuje system kopii serwera. Archiwum usuń przez kosz.",
		}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
