// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package forbiddentermstext implements language.forbidden-terms-text.
package forbiddentermstext

import (
	"fmt"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/data"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/sourcetext"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/textutil"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const (
	quoteMarker      = "nazwy-ok"
	quoteStart       = "nazwy-ok:start"
	quoteEnd         = "nazwy-ok:end"
	maxInflection    = 3
	shortTerm        = 5
	maxFindingsCount = 10
)

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:          "language.forbidden-terms-text",
		Title:       "Tekst (dokument, komentarz, odpowiedź) nie zawiera określenia zakazanego w tekstach.",
		Standard:    "Wykaz określeń zakazanych (data/forbidden-terms.tsv, zasięg text i any; słownik pojęć, rozdz. 11).",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{
			{Actions: []event.Action{event.FileWrite, event.FileEdit}, FileTypes: []classify.FileType{
				classify.Markdown, classify.Text, classify.Go, classify.Python, classify.Shell, classify.JavaScript,
				classify.TypeScript, classify.Rust, classify.Ruby, classify.Perl, classify.PHP,
			}},
			{Actions: []event.Action{event.MessageReply}},
		},
	}
}

type occurrence struct {
	term data.ForbiddenTerm
	line int
}

func (rule) Check(ctx *module.Context) []module.Result {
	text, _ := ctx.Content()
	current := find(ctx.Info.FileType, text)
	if ctx.Event.Object.PreviousContent != nil {
		before := map[string]int{}
		for _, o := range find(ctx.Info.FileType, *ctx.Event.Object.PreviousContent) {
			before[o.term.Term]++
		}
		current = newOccurrences(current, before)
	}
	var results []module.Result
	for _, o := range current {
		results = append(results, module.Result{
			Message: fmt.Sprintf("Tekst w wierszu %d zawiera zakazane określenie „%s” (%s).", o.line, o.term.Term, o.term.Note),
			Fix:     "Użyj terminu obowiązującego: " + o.term.Replacement + ".",
			Line:    o.line,
		})
		if len(results) == maxFindingsCount {
			break
		}
	}
	return results
}

// newOccurrences keeps only occurrences above the count present before the edit.
func newOccurrences(current []occurrence, before map[string]int) []occurrence {
	seen := map[string]int{}
	var kept []occurrence
	for _, o := range current {
		seen[o.term.Term]++
		if seen[o.term.Term] > before[o.term.Term] {
			kept = append(kept, o)
		}
	}
	return kept
}

func find(fileType classify.FileType, text string) []occurrence {
	var segments []segment
	if sourcetext.Supported(fileType) {
		for _, c := range sourcetext.Comments(fileType, text) {
			segments = append(segments, segment{text: c.Text, line: c.Line})
		}
	} else {
		segments = proseSegments(text)
	}
	var found []occurrence
	for _, s := range segments {
		words := textutil.Words(s.text)
		for i := range words {
			for _, term := range data.ForbiddenTerms() {
				if term.Applies(data.ScopeText) && matchesAt(words, i, strings.Fields(term.Term)) {
					found = append(found, occurrence{term: term, line: s.line + words[i].Line - 1})
				}
			}
		}
	}
	return found
}

type segment struct {
	text string
	line int
}

// proseSegments returns text lines without quoted fragments marked with nazwy-ok.
func proseSegments(text string) []segment {
	var segments []segment
	quoted := false
	for i, line := range strings.Split(text, "\n") {
		switch {
		case strings.Contains(line, quoteStart):
			quoted = true
		case strings.Contains(line, quoteEnd):
			quoted = false
		case !quoted && !strings.Contains(line, quoteMarker):
			segments = append(segments, segment{text: line, line: i + 1})
		}
	}
	return segments
}

func matchesAt(words []textutil.Word, at int, parts []string) bool {
	if len(parts) == 0 || at+len(parts) > len(words) {
		return false
	}
	for j, part := range parts {
		if !inflectedForm(textutil.Fold(words[at+j].Text), part) {
			return false
		}
	}
	return true
}

// inflectedForm accepts Polish endings; terms longer than shortTerm may change their last two letters.
func inflectedForm(word, term string) bool {
	stem := term
	if len(term) > shortTerm {
		stem = term[:len(term)-2]
	}
	return strings.HasPrefix(word, stem) && len(word) >= len(stem) && len(word)-len(term) <= maxInflection
}

func init() { registry.Register(rule{}) }
