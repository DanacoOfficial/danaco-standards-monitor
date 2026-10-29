// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package sessiondirectoryform implements lifecycle.session-directory-form.
package sessiondirectoryform

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	sessionProject = regexp.MustCompile(`^danaco-[a-z0-9-]+$`)
	sessionID      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-[0-9a-z]{6,}$`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:            "lifecycle.session-directory-form",
		Title:         "Katalog sesji ma formę danaco-<projekt>/RRRR-MM-DD-<identyfikator>.",
		Standard:      "Zasada sesji Danaco: katalog sesji jest wskazany ścieżką `<konto>/sessions/danaco-<projekt>/<data>-<id>/`; `<id>` jest 6+ znakami heksadecymalnymi albo alfanumerycznymi.",
		Severity:      verdict.Warning,
		DefaultMode:   verdict.Warn,
		Triggers:      []module.Trigger{{Actions: []event.Action{event.FileWrite, event.ScanPath}}},
		NeedsManifest: true,
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	users := strings.TrimSuffix(ctx.Manifest.Paths.Users, "/")
	path := ctx.Event.Object.Path
	if users == "" || !strings.HasPrefix(path, users+"/") {
		return nil
	}
	rest := strings.TrimPrefix(path, users+"/")
	parts := strings.Split(rest, "/")
	// Oczekujemy co najmniej: <account>/<account>/sessions/<projekt>/<data-id>
	if len(parts) < 3 || parts[2] != "sessions" {
		return nil
	}
	project := ""
	identifier := ""
	if len(parts) >= 4 {
		project = parts[3]
	}
	if len(parts) >= 5 {
		identifier = parts[4]
	}
	if project == "" {
		return []module.Result{{
			Message: "Ścieżka pod sessions/ nie wskazuje projektu (brak segmentu danaco-<projekt>).",
			Fix:     "Uzupełnij ścieżkę o katalog projektu: sessions/danaco-<projekt>/<RRRR-MM-DD>-<id>/.",
		}}
	}
	if !sessionProject.MatchString(project) {
		return []module.Result{{
			Message: "Segment projektu sesji „" + project + "” nie ma formy danaco-<projekt>.",
			Fix:     "Nadaj katalogowi projektu nazwę `danaco-<nazwa>` z małymi literami ASCII i myślnikami.",
		}}
	}
	if identifier == "" {
		return []module.Result{{
			Message: "Ścieżka pod sessions/danaco-" + project + "/ nie wskazuje identyfikatora sesji.",
			Fix:     "Uzupełnij ścieżkę o katalog identyfikatora: `<RRRR-MM-DD>-<id>`; identyfikator ma co najmniej 6 znaków.",
		}}
	}
	if !sessionID.MatchString(identifier) {
		return []module.Result{{
			Message: "Identyfikator sesji „" + identifier + "” nie ma formy RRRR-MM-DD-<identyfikator>.",
			Fix:     "Nadaj identyfikatorowi sesji formę `RRRR-MM-DD-<id>`, np. 2026-10-29-ab12cd34.",
		}}
	}
	return nil
}

func init() { registry.Register(rule{}) }
