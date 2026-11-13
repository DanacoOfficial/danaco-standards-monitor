// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package data embeds rule data shared by several modules.
package data

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed forbidden-terms.tsv
var forbiddenTermsTSV string

//go:embed polish-name-members.tsv
var polishNameMembersTSV string

type Scope string

const (
	ScopeName Scope = "name"
	ScopeText Scope = "text"
	ScopeAny  Scope = "any"
)

// ForbiddenTerm is one row of forbidden-terms.tsv; Term is lower case without diacritics.
type ForbiddenTerm struct {
	Term        string
	Replacement string
	Scope       Scope
	Note        string
}

var (
	termsOnce sync.Once
	terms     []ForbiddenTerm
)

func ForbiddenTerms() []ForbiddenTerm {
	termsOnce.Do(func() { terms = parseForbiddenTerms(forbiddenTermsTSV) })
	return terms
}

func parseForbiddenTerms(text string) []ForbiddenTerm {
	var result []ForbiddenTerm
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 3 || cols[0] == "term" {
			continue
		}
		row := ForbiddenTerm{Term: strings.TrimSpace(cols[0]), Replacement: strings.TrimSpace(cols[1]), Scope: Scope(strings.TrimSpace(cols[2]))}
		if len(cols) > 3 {
			row.Note = strings.TrimSpace(cols[3])
		}
		result = append(result, row)
	}
	return result
}

// Applies reports whether the term applies to the requested scope.
func (t ForbiddenTerm) Applies(s Scope) bool {
	return t.Scope == ScopeAny || t.Scope == s
}

// PolishNameMember is one row of polish-name-members.tsv.
type PolishNameMember struct {
	Member string
	Hint   string
}

var (
	membersOnce sync.Once
	members     map[string]PolishNameMember
)

// PolishNameMembers returns the set of Polish members keyed by the ASCII-folded member string.
func PolishNameMembers() map[string]PolishNameMember {
	membersOnce.Do(func() { members = parsePolishMembers(polishNameMembersTSV) })
	return members
}

func parsePolishMembers(text string) map[string]PolishNameMember {
	result := map[string]PolishNameMember{}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if cols[0] == "member" {
			continue
		}
		row := PolishNameMember{Member: strings.TrimSpace(cols[0])}
		if len(cols) > 1 {
			row.Hint = strings.TrimSpace(cols[1])
		}
		if row.Member != "" {
			result[row.Member] = row
		}
	}
	return result
}
