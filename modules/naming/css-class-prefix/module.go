// Package cssclassprefix implements naming.css-class-prefix.
package cssclassprefix

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// classReference odczytuje nazwę klasy po kropce: `.panel-shell > .btn-primary`.
var classReference = regexp.MustCompile(`\.([A-Za-z_][A-Za-z0-9_-]*)`)

// allowedPrefixes to przedrostki komponentów interfejsu Danaco; każdy segment klasy przed pierwszym myślnikiem.
var allowedPrefixes = map[string]bool{
	"danaco": true,
	"app":    true, "page": true, "shell": true, "panel": true, "view": true,
	"nav": true, "tab": true, "menu": true, "toolbar": true,
	"card": true, "widget": true, "list": true, "grid": true, "row": true, "col": true,
	"form": true, "field": true, "input": true, "btn": true, "icon": true,
	"status": true, "state": true, "badge": true, "dialog": true, "popover": true,
	"is": true, "has": true, "u": true, "l": true,
}

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "naming.css-class-prefix",
		Title:       "Klasa CSS zaczyna się od przedrostka komponentu interfejsu Danaco (panel-, btn-, form-…).",
		Standard:    "Standard interfejsu Danaco: każdy panel ma własny przedrostek klas; style nie mieszają się między komponentami.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.CSS},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	if text == "" {
		return nil
	}
	seen := map[string]bool{}
	var results []module.Result
	for _, match := range classReference.FindAllStringSubmatchIndex(text, -1) {
		class := text[match[2]:match[3]]
		if seen[class] || isAllowed(class) {
			continue
		}
		seen[class] = true
		results = append(results, module.Result{
			Message: fmt.Sprintf("Klasa CSS `.%s` nie ma przedrostka komponentu Danaco (w wierszu %d).", class, textutil.LineOf(text, match[0])),
			Fix:     "Nadaj klasie przedrostek komponentu, np. `panel-…`, `btn-…`, `form-…`, `card-…`, `danaco-…`; każdy panel ma własną grupę klas.",
			Line:    textutil.LineOf(text, match[0]),
		})
		if len(results) == maxFindings {
			break
		}
	}
	return results
}

func isAllowed(class string) bool {
	prefix := class
	if i := strings.IndexByte(class, '-'); i > 0 {
		prefix = class[:i]
	} else {
		return false
	}
	return allowedPrefixes[strings.ToLower(prefix)]
}

func init() { registry.Register(rule{}) }
