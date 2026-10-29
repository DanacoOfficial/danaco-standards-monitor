// Package codefencelanguage implements docs.code-fence-language.
package codefencelanguage

import (
	"fmt"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// fenceStart pasuje do otwierającego trzech-znakowego ogrodzenia bloku kodu
// (CommonMark fenced code block) na początku wiersza; wyklucza zamykające ogrodzenie bez następującej linii.
var fenceStart = regexp.MustCompile("(?m)^(?:[ ]{0,3})```([^\\n`]*)$")

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "docs.code-fence-language",
		Title:       "Blok kodu w Markdown ma podany język (np. ```go, ```bash).",
		Standard:    "Konwencja Danaco dla dokumentacji: ogrodzony blok kodu niesie identyfikator języka; włącza podświetlenie i pozwala wyodrębnić fragmenty narzędziami.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Markdown},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	matches := fenceStart.FindAllStringSubmatchIndex(text, -1)
	var results []module.Result
	for i, m := range matches {
		if i%2 == 1 {
			continue // nieparzyste trafienie to zamykające ogrodzenie bloku
		}
		info := text[m[2]:m[3]]
		if info != "" {
			continue
		}
		line := textutil.LineOf(text, m[0])
		results = append(results, module.Result{
			Message: fmt.Sprintf("Blok kodu w wierszu %d nie ma podanego języka (``` bez identyfikatora).", line),
			Fix:     "Podaj język po otwierającym ogrodzeniu bloku, np. ```go, ```bash, ```json; dla czystego tekstu zapisz ```text.",
			Line:    line,
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func init() { registry.Register(rule{}) }
