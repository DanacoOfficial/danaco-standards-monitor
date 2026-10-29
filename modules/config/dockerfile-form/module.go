// Package dockerfileform implements config.dockerfile-form.
package dockerfileform

import (
	"path"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	userInstruction = regexp.MustCompile(`(?mi)^\s*USER\s+(\S+)`)
	healthcheck     = regexp.MustCompile(`(?mi)^\s*HEALTHCHECK\s`)
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "config.dockerfile-form",
		Title:       "Dockerfile ustala konto nie-root instrukcją USER i deklaruje HEALTHCHECK.",
		Standard:    "Standard konteneryzacji Danaco: obraz działa pod kontem nie-root; obraz wystawiający usługi zgłasza stan przez HEALTHCHECK.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	base := path.Base(ctx.Event.Object.Path)
	if base != "Dockerfile" && !strings.HasPrefix(base, "Dockerfile.") {
		return nil
	}
	text, _ := ctx.Content()
	var results []module.Result
	users := userInstruction.FindAllStringSubmatch(text, -1)
	hasNonRootUser := false
	for _, u := range users {
		name := u[1]
		if name != "root" && name != "0" && name != "0:0" {
			hasNonRootUser = true
			break
		}
	}
	if !hasNonRootUser {
		results = append(results, module.Result{
			Message: "Dockerfile " + ctx.Event.Object.Path + " nie ustawia konta nie-root instrukcją `USER`.",
			Fix:     "Dodaj przed `ENTRYPOINT`/`CMD` instrukcję `USER <nazwa>` (konto nie-root założone wcześniej w pliku), np. `USER danaco`.",
		})
	}
	if !healthcheck.MatchString(text) {
		results = append(results, module.Result{
			Message: "Dockerfile " + ctx.Event.Object.Path + " nie zawiera instrukcji `HEALTHCHECK`.",
			Fix:     "Dodaj `HEALTHCHECK CMD <polecenie>` zgłaszający stan usługi; silnik kontenerów raportuje niedostępność po pierwszym nieudanym sprawdzeniu.",
		})
	}
	return results
}

func init() { registry.Register(rule{}) }
