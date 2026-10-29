// Package commitnowip implements vcs.commit-no-wip.
package commitnowip

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	commitmessage "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var wipMarker = regexp.MustCompile(`(?i)(?:^|[\s:(\[\]])(wip|work[-\s]in[-\s]progress|todo|fixme|xxx|placeholder|chwilowo|tymczas(?:owo|ow[yaei]))(?:$|[\s:)\]])`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "vcs.commit-no-wip",
		Title:       "Pierwsza linia commitu nie zawiera znaczników pracy w toku (WIP, TODO, FIXME).",
		Standard:    "Konwencja Danaco: do głównej gałęzi trafiają commity gotowe; oznaczenia pracy w toku rozstrajają historię i blokują automatyczny dziennik zmian.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.GitCommit}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	message := commitmessage.ExtractMessage(ctx.Event.Object.Command)
	if message == "" {
		return nil
	}
	subject := strings.SplitN(message, "\n", 2)[0]
	if !wipMarker.MatchString(subject) {
		return nil
	}
	return []module.Result{{
		Message: "Pierwsza linia commitu zawiera znacznik pracy w toku: „" + subject + "”.",
		Fix:     "Dokończ zmianę i zapisz commit z opisem końcowym; znaczniki WIP, TODO, FIXME i pokrewne wyłącz przed zapisaniem commitu.",
	}}
}

func init() { registry.Register(rule{}) }
