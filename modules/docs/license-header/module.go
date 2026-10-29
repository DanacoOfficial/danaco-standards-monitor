// Package licenseheader implements docs.license-header.
package licenseheader

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/sourcetext"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var marker = regexp.MustCompile(`(?i)(SPDX-License-Identifier|©|\(c\)|Copyright|Danaco Holding Group)`)

const headerCharacters = 1024

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.license-header",
		Title:       "Plik kodu w repozytorium Danaco rozpoczyna się nagłówkiem z adnotacją licencji albo prawami autorskimi.",
		Standard:    "Standard autorskich praw Danaco: pliki wnoszące kod zawierają nagłówek wskazujący prawa autorskie Danaco Holding Group albo adnotację SPDX-License-Identifier (dla kodu udostępnianego na licencji otwartej).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Object.PreviousContent != nil {
		return nil
	}
	text, _ := ctx.Content()
	head := text
	if len(head) > headerCharacters {
		head = head[:headerCharacters]
	}
	if hasMarker(ctx.Info.FileType, head) {
		return nil
	}
	return []module.Result{{
		Message: "Nowy plik kodu nie ma nagłówka z adnotacją licencji ani prawami autorskimi.",
		Fix:     "Dopisz w nagłówku pliku: `// SPDX-License-Identifier: <identyfikator>` albo `// © 2025–2026 Danaco Holding Group`.",
		Line:    1,
	}}
}

func hasMarker(ft classify.FileType, head string) bool {
	if marker.MatchString(head) {
		return true
	}
	if !sourcetext.Supported(ft) {
		return false
	}
	for _, c := range sourcetext.Comments(ft, head) {
		if marker.MatchString(c.Text) {
			return true
		}
	}
	return false
}

var _ = strings.Contains

func init() { registry.Register(rule{}) }
