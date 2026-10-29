// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package sourcetext extracts comments from program source without executing it.
package sourcetext

import (
	"strings"
	"unicode/utf8"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/classify"
)

// Comment is a comment block; consecutive line comments on adjacent lines form one block.
type Comment struct {
	Text     string
	Line     int
	EndLine  int
	RawRunes int
	block    bool
}

type syntax struct {
	line         string
	blockOpen    string
	blockClose   string
	backtick     bool
	hashAnywhere bool
	triple       bool
}

var syntaxes = map[classify.FileType]syntax{
	classify.Go:         {line: "//", blockOpen: "/*", blockClose: "*/", backtick: true},
	classify.JavaScript: {line: "//", blockOpen: "/*", blockClose: "*/", backtick: true},
	classify.TypeScript: {line: "//", blockOpen: "/*", blockClose: "*/", backtick: true},
	classify.Rust:       {line: "//", blockOpen: "/*", blockClose: "*/"},
	classify.PHP:        {line: "//", blockOpen: "/*", blockClose: "*/"},
	classify.CSS:        {blockOpen: "/*", blockClose: "*/"},
	classify.Python:     {line: "#", hashAnywhere: true, triple: true},
	classify.Shell:      {line: "#"},
	classify.Ruby:       {line: "#", hashAnywhere: true},
	classify.Perl:       {line: "#", hashAnywhere: true},
}

// Supported reports whether comments of the file type can be extracted.
func Supported(t classify.FileType) bool {
	_, ok := syntaxes[t]
	return ok
}

// Comments returns comment blocks of the source in order of appearance.
func Comments(t classify.FileType, src string) []Comment {
	syn, ok := syntaxes[t]
	if !ok {
		return nil
	}
	var raw []Comment
	line := 1
	i := 0
	if strings.HasPrefix(src, "#!") {
		for i < len(src) && src[i] != '\n' {
			i++
		}
	}
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			line++
			i++
		case syn.blockOpen != "" && strings.HasPrefix(src[i:], syn.blockOpen):
			end := strings.Index(src[i+len(syn.blockOpen):], syn.blockClose)
			stop := len(src)
			if end >= 0 {
				stop = i + len(syn.blockOpen) + end + len(syn.blockClose)
			}
			body := src[i:stop]
			text := strings.TrimSuffix(strings.TrimPrefix(body, syn.blockOpen), syn.blockClose)
			raw = append(raw, Comment{Text: clean(text), Line: line, EndLine: line + strings.Count(body, "\n"), RawRunes: utf8.RuneCountInString(body), block: true})
			line += strings.Count(body, "\n")
			i = stop
		case syn.line != "" && strings.HasPrefix(src[i:], syn.line) && (syn.line != "#" || syn.hashAnywhere || i == 0 || isSpace(src[i-1])):
			stop := strings.IndexByte(src[i:], '\n')
			if stop < 0 {
				stop = len(src) - i
			}
			body := src[i : i+stop]
			raw = append(raw, Comment{Text: clean(strings.TrimPrefix(body, syn.line)), Line: line, EndLine: line, RawRunes: utf8.RuneCountInString(body)})
			i += stop
		case syn.triple && (strings.HasPrefix(src[i:], `"""`) || strings.HasPrefix(src[i:], `'''`)):
			quote := src[i : i+3]
			end := strings.Index(src[i+3:], quote)
			stop := len(src)
			if end >= 0 {
				stop = i + 3 + end + 3
			}
			line += strings.Count(src[i:stop], "\n")
			i = stop
		case c == '"' || c == '\'' || (c == '`' && syn.backtick):
			i = skipString(src, i, &line)
		default:
			i++
		}
	}
	return merge(raw)
}

func skipString(src string, i int, line *int) int {
	quote := src[i]
	i++
	for i < len(src) {
		switch src[i] {
		case '\\':
			if quote != '`' {
				i += 2
				continue
			}
		case '\n':
			if quote != '`' {
				return i
			}
			*line++
		case quote:
			return i + 1
		}
		i++
	}
	return i
}

func merge(raw []Comment) []Comment {
	var out []Comment
	for _, c := range raw {
		if n := len(out); n > 0 && !c.block && !out[n-1].block && out[n-1].EndLine+1 == c.Line {
			prev := &out[n-1]
			prev.Text = strings.TrimSpace(prev.Text + " " + c.Text)
			prev.EndLine = c.Line
			prev.RawRunes += c.RawRunes
			continue
		}
		out = append(out, c)
	}
	return out
}

func clean(s string) string {
	fields := strings.Fields(strings.ReplaceAll(s, "*", " "))
	return strings.Join(fields, " ")
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == ';'
}
