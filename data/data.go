// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package data embeds rule data shared by several modules.
package data

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed polish-name-members.tsv
var polishNameMembersTSV string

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
