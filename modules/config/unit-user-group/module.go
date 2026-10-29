// Package unitusergroup implements config.unit-user-group.
package unitusergroup

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	serviceSection = regexp.MustCompile(`(?m)^\[Service\]`)
	userLine       = regexp.MustCompile(`(?m)^User\s*=\s*([^\s]+)`)
	groupLine      = regexp.MustCompile(`(?m)^Group\s*=\s*([^\s]+)`)
	typeLine       = regexp.MustCompile(`(?m)^Type\s*=\s*([^\s]+)`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.unit-user-group",
		Title:       "Jednostka usługi (poza Type=oneshot) ma pola User= i Group=.",
		Standard:    "Standard jednostek Danaco: usługa stale działająca pracuje jako wyznaczone konto; brak User= uruchamia usługę jako root.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{classify.Systemd},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Info.Ext != "service" {
		return nil
	}
	text, _ := ctx.Content()
	if !serviceSection.MatchString(text) {
		return nil
	}
	if typeMatch := typeLine.FindStringSubmatch(text); typeMatch != nil && strings.EqualFold(typeMatch[1], "oneshot") {
		return nil
	}
	var missing []string
	if !userLine.MatchString(text) {
		missing = append(missing, "User")
	}
	if !groupLine.MatchString(text) {
		missing = append(missing, "Group")
	}
	if len(missing) == 0 {
		return nil
	}
	return []module.Result{{
		Message: "Jednostka usługi " + ctx.Info.Base + " nie zawiera pola: " + strings.Join(missing, ", ") + ".",
		Fix:     "Dopisz User=<konto> i Group=<grupa> w sekcji [Service]; usługi stale działające nie powinny startować jako root.",
	}}
}

func init() { registry.Register(rule{}) }
