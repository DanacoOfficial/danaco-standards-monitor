// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commitnowip implements vcs.commit-no-wip.
package commitnowip

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
	commitmessage "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)

var wipMarker = regexp.MustCompile(`(?i)(?:^|[\s:,.;!?()\[\]{}"'/_])(wip|work[-\s]in[-\s]progress|todo|fixme|xxx|placeholder|chwilowo|tymczasow[yaeioąęłą]*)(?:$|[\s:,.;!?()\[\]{}"'/_])`)

var scopeExtract = regexp.MustCompile(`^[a-zA-Z]+\(([^)]*)\)!?:`)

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
	scanned := redactScope(subject)
	if !wipMarker.MatchString(scanned) {
		return nil
	}
	return []module.Result{{
		Message: "Pierwsza linia commitu zawiera znacznik pracy w toku: „" + subject + "”.",
		Fix:     "Dokończ zmianę i zapisz commit z opisem końcowym; znaczniki WIP, TODO, FIXME i pokrewne wyłącz przed zapisaniem commitu.",
	}}
}

// redactScope zastępuje zawartość nawiasu scope spacjami, by znaczniki pracy w toku
// nie trafiały na nazwę modułu Conventional Commits (fix(todo):, feat(xxx):).
func redactScope(subject string) string {
	match := scopeExtract.FindStringSubmatchIndex(subject)
	if match == nil {
		return subject
	}
	start, end := match[2], match[3]
	return subject[:start] + strings.Repeat(" ", end-start) + subject[end:]
}

func init() { registry.Register(rule{}) }
