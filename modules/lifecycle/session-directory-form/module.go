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

var sessionDirectory = regexp.MustCompile(`^danaco-[a-z0-9-]+/\d{4}-\d{2}-\d{2}-[0-9a-z]{6,}$`)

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
	parts := strings.SplitN(rest, "/", 6)
	if len(parts) < 5 || parts[2] != "sessions" {
		return nil
	}
	segment := parts[3] + "/" + parts[4]
	if sessionDirectory.MatchString(segment) {
		return nil
	}
	return []module.Result{{
		Message: "Katalog sesji " + segment + " nie ma formy danaco-<projekt>/RRRR-MM-DD-<identyfikator>.",
		Fix:     "Nadaj katalogowi sesji ścieżkę np. danaco-nexus-server/2026-10-29-ab12cd34; identyfikator ma co najmniej 6 znaków.",
	}}
}

func init() { registry.Register(rule{}) }
