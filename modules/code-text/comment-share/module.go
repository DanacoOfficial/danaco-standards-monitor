// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package commentshare implements code-text.comment-share.
package commentshare

import (
	"fmt"
	"unicode/utf8"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/sourcetext"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const (
	MinimumFileRunes = 600
	MaximumShare     = 0.20
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "code-text.comment-share",
		Title:       "Komentarze zajmują mniej niż 20% znaków pliku kodu (pliki od 600 znaków).",
		Standard:    "Skill engineering-discipline (reguły kodu produkcyjnego Danaco): udział komentarzy poniżej 20% na plikach od 600 znaków.",
		Severity:    verdict.Error,
		DefaultMode: verdict.Block,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite, event.FileEdit},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.Perl, classify.PHP, classify.CSS,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	total := utf8.RuneCountInString(text)
	if total < MinimumFileRunes {
		return nil
	}
	commentRunes := 0
	for _, c := range sourcetext.Comments(ctx.Info.FileType, text) {
		commentRunes += c.RawRunes
	}
	share := float64(commentRunes) / float64(total)
	if share < MaximumShare {
		return nil
	}
	return []module.Result{{
		Message: fmt.Sprintf("Komentarze zajmują %.1f%% znaków pliku (próg %.0f%%).", share*100, MaximumShare*100),
		Fix:     "Usuń komentarze powtarzające nazwę albo treść kodu; zostaw tylko informację, której z kodu nie widać.",
	}}
}

func init() { registry.Register(rule{}) }
