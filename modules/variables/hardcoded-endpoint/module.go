// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package hardcodedendpoint implements variables.hardcoded-endpoint.
package hardcodedendpoint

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

var (
	urlEndpoint = regexp.MustCompile(`(?i)\b(?:https?|wss?|tcp|unix|grpc|amqp|smtp|ftp|sftp|postgres(?:ql)?|mysql|mariadb|mongodb(?:\+srv)?|redis|rediss|memcached|cassandra|clickhouse|kafka|nats):\/\/[^\s"'\x60]+`)
	ipv4Address = regexp.MustCompile(`(?:^|[\s"'\x60=:(,])((?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?))\b`)
	loopbackURL = regexp.MustCompile(`^(?i)\w+:\/\/(127\.|localhost\b|\[::1\])`)
)

const maxFindings = 5

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "variables.hardcoded-endpoint",
		Title:       "Kod nie zawiera adresów usług wpisanych na sztywno; adresy pochodzą z konfiguracji.",
		Standard:    "Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na sztywno.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	previous := ""
	if ctx.Event.Object.PreviousContent != nil {
		previous = *ctx.Event.Object.PreviousContent
	}
	var results []module.Result
	addFinding := func(value string, idx int, kind string) {
		results = append(results, module.Result{
			Message: fmt.Sprintf("%s %q jest wpisany na sztywno (wiersz %d).", kind, value, textutil.LineOf(text, idx)),
			Fix:     "Odczytuj adres ze zmiennej środowiska albo z konfiguracji wskazanej w manifeście serwera (sekcja network).",
			Line:    textutil.LineOf(text, idx),
		})
	}
	for _, match := range urlEndpoint.FindAllStringIndex(text, -1) {
		value := text[match[0]:match[1]]
		if loopbackURL.MatchString(value) || strings.Contains(previous, value) {
			continue
		}
		addFinding(value, match[0], "Adres usługi")
		if len(results) == maxFindings {
			return results
		}
	}
	for _, match := range ipv4Address.FindAllStringSubmatchIndex(text, -1) {
		value := text[match[2]:match[3]]
		if isLoopbackIP(value) || isSemverTail(text, match[0]) || strings.Contains(previous, value) {
			continue
		}
		addFinding(value, match[2], "Adres IPv4")
		if len(results) == maxFindings {
			return results
		}
	}
	return results
}

func isLoopbackIP(value string) bool {
	return strings.HasPrefix(value, "127.") || value == "0.0.0.0" || strings.HasPrefix(value, "255.255")
}

func isSemverTail(text string, offset int) bool {
	start := offset - 32
	if start < 0 {
		start = 0
	}
	context := strings.ToLower(text[start:offset])
	return strings.Contains(context, "version") || strings.Contains(context, "schema") || strings.Contains(context, "release")
}

func init() { registry.Register(rule{}) }
