// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package classify derives object categories used to select modules.
package classify

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
)

type FileType string

const (
	Any        FileType = "*"
	Go         FileType = "go"
	Python     FileType = "python"
	Shell      FileType = "shell"
	JavaScript FileType = "javascript"
	TypeScript FileType = "typescript"
	Rust       FileType = "rust"
	Ruby       FileType = "ruby"
	Perl       FileType = "perl"
	PHP        FileType = "php"
	Markdown   FileType = "markdown"
	JSON       FileType = "json"
	YAML       FileType = "yaml"
	TOML       FileType = "toml"
	TSV        FileType = "tsv"
	Text       FileType = "text"
	Systemd    FileType = "systemd"
	HTML       FileType = "html"
	CSS        FileType = "css"
	Other      FileType = "other"
	None       FileType = "none"
)

var extensionTypes = map[string]FileType{
	"go": Go, "py": Python, "sh": Shell, "bash": Shell, "zsh": Shell, "js": JavaScript, "mjs": JavaScript,
	"cjs": JavaScript, "jsx": JavaScript, "ts": TypeScript, "tsx": TypeScript, "mts": TypeScript, "rs": Rust,
	"rb": Ruby, "pl": Perl, "pm": Perl, "php": PHP, "md": Markdown, "json": JSON, "jsonl": JSON, "yaml": YAML,
	"yml": YAML, "toml": TOML, "tsv": TSV, "txt": Text, "service": Systemd, "timer": Systemd, "socket": Systemd,
	"path": Systemd, "mount": Systemd, "target": Systemd, "html": HTML, "htm": HTML, "css": CSS,
}

var interpreterTypes = map[string]FileType{
	"sh": Shell, "bash": Shell, "zsh": Shell, "dash": Shell, "python": Python, "python3": Python, "node": JavaScript,
	"ruby": Ruby, "perl": Perl, "php": PHP,
}

// codeTypes are file types holding program code checked by code-text and variables rules.
var codeTypes = map[FileType]bool{
	Go: true, Python: true, Shell: true, JavaScript: true, TypeScript: true, Rust: true, Ruby: true, Perl: true, PHP: true,
}

// scriptTypes are interpreted languages counted as scripts by layout rules.
var scriptTypes = map[FileType]bool{
	Python: true, Shell: true, JavaScript: true, TypeScript: true, Ruby: true, Perl: true, PHP: true,
}

type Info struct {
	Actions  []event.Action
	Kind     event.Kind
	Path     string
	Base     string
	Ext      string
	FileType FileType
	IsCode   bool
	IsScript bool
	IsDoc    bool
}

var shebang = regexp.MustCompile(`^#!\s*(?:/usr/bin/env\s+(?:-\S+\s+)*)?(?:\S*/)?([A-Za-z0-9._-]+)`)

// Of classifies an event; the first element of Actions is the reported action.
func Of(ev *event.Event) Info {
	info := Info{Actions: []event.Action{ev.Action}, Kind: ev.Object.Kind, Path: ev.Object.Path, FileType: None}
	if ev.Object.Path != "" {
		info.Base = filepath.Base(ev.Object.Path)
		info.Ext = strings.ToLower(strings.TrimPrefix(filepath.Ext(info.Base), "."))
		info.FileType = typeOf(info.Ext, ev.Object.Text())
		info.IsCode = codeTypes[info.FileType]
		info.IsScript = scriptTypes[info.FileType]
		info.IsDoc = info.FileType == Markdown || info.FileType == Text
	}
	if ev.Action == event.ShellCommand {
		info.Actions = append(info.Actions, GitActions(ev.Object.Command)...)
	}
	return info
}

func typeOf(ext, content string) FileType {
	if t, ok := extensionTypes[ext]; ok {
		return t
	}
	if m := shebang.FindStringSubmatch(firstLine(content)); m != nil {
		name := strings.TrimRight(m[1], "0123456789.")
		if t, ok := interpreterTypes[m[1]]; ok {
			return t
		}
		if t, ok := interpreterTypes[name]; ok {
			return t
		}
	}
	return Other
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

var gitInvocation = regexp.MustCompile(`(?:^|[;&|(]\s*|\s)git(?:\s+-[cC]\s+\S+|\s+--[a-z-]+(?:=\S+)?)*\s+(commit|push)\b`)

// GitActions detects git commit and push invocations inside a shell command.
func GitActions(command string) []event.Action {
	var actions []event.Action
	seen := map[string]bool{}
	for _, m := range gitInvocation.FindAllStringSubmatch(command, -1) {
		if seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		if m[1] == "commit" {
			actions = append(actions, event.GitCommit)
		} else {
			actions = append(actions, event.GitPush)
		}
	}
	return actions
}

// HasAction reports whether the classified event includes the action.
func (i Info) HasAction(a event.Action) bool {
	for _, x := range i.Actions {
		if x == a {
			return true
		}
	}
	return false
}
