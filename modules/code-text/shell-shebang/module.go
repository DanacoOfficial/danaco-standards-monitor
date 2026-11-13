// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package shellshebang implements code-text.shell-shebang.
package shellshebang

import (
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.shell-shebang",
		Title:       "Skrypt powłoki (sh, bash, zsh) rozpoczyna się dyrektywą shebang.",
		Standard:    "POSIX i konwencja Linux: skrypt uruchamialny zaczyna się od `#!/bin/sh` albo `#!/usr/bin/env bash`; brak shebangu wymusza interpretację przez bieżącą powłokę i prowadzi do różnic zachowania.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions:   []event.Action{event.FileWrite},
			FileTypes: []classify.FileType{classify.Shell},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Object.PreviousContent != nil && *ctx.Event.Object.PreviousContent != "" {
		return nil
	}
	text, err := ctx.Content()
	if err != nil {
		return nil
	}
	if text == "" {
		return nil
	}
	if strings.HasPrefix(text, "#!") {
		return nil
	}
	return []module.Result{{
		Message: "Plik powłoki " + ctx.Info.Base + " nie rozpoczyna się od dyrektywy shebang.",
		Fix:     "Dodaj w pierwszej linii: `#!/bin/sh` (albo `#!/usr/bin/env bash` dla bash, `#!/usr/bin/env zsh` dla zsh).",
		Line:    1,
	}}
}

func init() { registry.Register(rule{}) }
