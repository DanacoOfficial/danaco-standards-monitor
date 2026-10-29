// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package cronwrite implements access.cron-write.
package cronwrite

import (
	"path"
	"regexp"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

// cronPath pokrywa /etc/crontab, /etc/cron.d/*, /etc/cron.{hourly,daily,weekly,monthly}/*,
// /etc/anacrontab oraz katalogi crontabs użytkowników.
var cronPath = regexp.MustCompile(`^(?:/etc/crontab(?:/|$)|/etc/cron\.(?:d|hourly|daily|weekly|monthly)(?:/|$)|/etc/anacrontab(?:/|$)|/var/spool/cron(?:/|$))`)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.cron-write",
		Title:       "Zapis plików harmonogramu cron jest zarezerwowany dla usługi i konta administracyjnego.",
		Standard:    "Zasada uprawnień Danaco: harmonogramy cron wprowadza wyłącznie usługa wdrożeniowa albo konto administracyjne; agent nie modyfikuje harmonogramu samodzielnie.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers:    []module.Trigger{{Actions: []event.Action{event.FileWrite, event.FileEdit, event.FileDelete}}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	raw := ctx.Event.Object.Path
	clean := path.Clean(raw)
	if !cronPath.MatchString(clean) {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Zmiana harmonogramu cron w " + raw + " przez konto o roli " + string(role) + ".",
		Fix:     "Harmonogram cron wprowadza usługa wdrożeniowa (rola `service`) albo konto administracyjne (rola `official`); agent zgłasza potrzebę do wdrożenia.",
	}}
}

func init() { registry.Register(rule{}) }
