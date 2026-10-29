// Package copybesideoriginal implements layout.copy-beside-original.
package copybesideoriginal

import (
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// copyName matches suffixes and markers of copies kept next to the original file.
var copyName = regexp.MustCompile(`(?i)(\.(bak|old|orig|save|swp|tmp)$|\.bak[-_.]|\.pre[-_][^/]*$|~$|\.~\d+~$|[-_.](kopia|copy|backup|stary|old|new|final|v\d+)(\.[a-z0-9]+)?$)`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "layout.copy-beside-original",
		Title:       "Plik nie jest kopią zostawioną obok oryginału.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: kopie, pliki .bak i backup/ obok plików są niedozwolone; historia zmian jest w git.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.ScanPath}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if !copyName.MatchString(ctx.Info.Base) {
		return nil
	}
	return []module.Result{{
		Message: "Plik " + ctx.Info.Base + " jest kopią obok oryginału; kopie i pliki .bak są niedozwolone.",
		Fix:     "Nie twórz kopii; poprzednia wersja jest w historii git. Istniejącą kopię usuń przez kosz.",
	}}
}

func init() { registry.Register(rule{}) }
