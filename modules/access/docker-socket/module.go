// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package dockersocket implements access.docker-socket.
package dockersocket

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const dockerSocket = "/var/run/docker.sock"

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "access.docker-socket",
		Title:       "Odwołanie do gniazda Dockera (docker.sock) w kodzie wymaga roli service.",
		Standard:    "Zasada bramy uprawnień Danaco: dostęp do gniazda Dockera daje równoważność prawom roota; dostępny tylko dla kont usług, nie dla agentów.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP, classify.YAML, classify.Systemd,
				classify.JSON, classify.TOML,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	currentCount := strings.Count(text, dockerSocket)
	if currentCount == 0 {
		return nil
	}
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	previousCount := strings.Count(previous, dockerSocket)
	if currentCount <= previousCount {
		return nil
	}
	role := ctx.Event.Actor.Role
	if role == event.RoleOfficial || role == event.RoleService {
		return nil
	}
	return []module.Result{{
		Message: "Plik odwołuje się do gniazda Dockera (" + dockerSocket + ").",
		Fix:     "Dostęp do gniazda Dockera jest zarezerwowany dla kont usług administracyjnych; agent korzysta z poleceń pośredniczących opisanych w manifeście.",
	}}
}

func init() { registry.Register(rule{}) }
