// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package licenseheader implements docs.license-header.
package licenseheader

import (
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/registry"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/sourcetext"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/spdx"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

var (
	copyrightMarker = regexp.MustCompile(`(?i)(©|\bCopyright\s|\bDanaco Holding Group\b|\(c\)\s*[12][0-9]{3})`)
	spdxLine        = regexp.MustCompile(`SPDX-License-Identifier:\s*([^\r\n]+?)\s*(?:\*/|-->|$)`)
)

const headerCharacters = 1024

type rule struct{}

func (rule) Meta() module.Meta {
	return module.Meta{
		ID:    "docs.license-header",
		Title: "Nagłówek pliku kodu zawiera deklarację licencji SPDX albo prawa autorskie.",
		Standard: "SPDX Specification 2.3 § 10 License Expressions; SPDX License List " +
			spdx.ListVersion + " (https://spdx.org/licenses/). Identyfikator Danaco: proprietary.",
		Severity:    verdict.Warning,
		DefaultMode: verdict.Warn,
		Triggers: []module.Trigger{{
			Actions: []event.Action{event.FileWrite},
			FileTypes: []classify.FileType{
				classify.Go, classify.Python, classify.Shell, classify.JavaScript, classify.TypeScript,
				classify.Rust, classify.Ruby, classify.PHP,
			},
		}},
	}
}

func (rule) Check(ctx *module.Context) []module.Result {
	if ctx.Event.Object.PreviousContent != nil {
		return nil
	}
	text, _ := ctx.Content()
	head := text
	if len(head) > headerCharacters {
		head = head[:headerCharacters]
	}
	if !sourcetext.Supported(ctx.Info.FileType) {
		if copyrightMarker.MatchString(head) || spdxLine.MatchString(head) {
			return nil
		}
		return missingHeader()
	}
	commentText := joinComments(ctx.Info.FileType, head)
	spdxExpr := findSPDXExpression(commentText)
	if spdxExpr == "" {
		if copyrightMarker.MatchString(commentText) {
			return nil
		}
		return missingHeader()
	}
	ids, err := spdx.Parse(spdxExpr)
	if err != nil {
		return []module.Result{{
			Message: "Wyrażenie SPDX w nagłówku pliku ma nieprawidłową formę: " + err.Error(),
			Fix:     "Nadaj formę zgodną z SPDX Specification 2.3 § 10, np. `MIT`, `Apache-2.0 OR MIT`, `GPL-3.0-or-later WITH Classpath-exception-2.0`.",
			Line:    1,
		}}
	}
	var unknown []string
	for _, id := range ids {
		if !spdx.IsKnown(id) {
			unknown = append(unknown, id)
		}
	}
	if len(unknown) > 0 {
		return []module.Result{{
			Message: "Identyfikator SPDX `" + strings.Join(unknown, ", ") + "` nie pochodzi z SPDX License List " + spdx.ListVersion + ".",
			Fix:     "Użyj identyfikatora z SPDX License List (https://spdx.org/licenses/) albo zarezerwowanego Danaco: proprietary, UNLICENSED.",
			Line:    1,
		}}
	}
	return nil
}

func missingHeader() []module.Result {
	return []module.Result{{
		Message: "Nowy plik kodu nie ma nagłówka z adnotacją licencji ani prawami autorskimi.",
		Fix:     "Dopisz w nagłówku pliku: `// SPDX-License-Identifier: <identyfikator>` albo `// © 2025-2026 Danaco Holding Group`.",
		Line:    1,
	}}
}

func joinComments(ft classify.FileType, head string) string {
	var parts []string
	for _, c := range sourcetext.Comments(ft, head) {
		parts = append(parts, c.Text)
	}
	return strings.Join(parts, "\n")
}

func findSPDXExpression(text string) string {
	m := spdxLine.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[1])
}

func init() { registry.Register(rule{}) }
