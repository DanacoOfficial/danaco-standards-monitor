// Package all links every module into the program; the layout test keeps this list complete.
package all

import (
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/access/programs-write"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/access/secret-in-content"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/access/unauthorized-write"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/agent-control/relative-path-in-reply"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/code-text/comment-length"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/code-text/comment-share"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/code-text/debug-output"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/docs/generated-header"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/docs/readme-template-sections"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/language/forbidden-terms-text"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/layout/copy-beside-original"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/layout/one-off-script"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/layout/probe-file-name"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/layout/self-made-backup"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/naming/danaco-prefix"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/naming/forbidden-terms-identifier"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/naming/forbidden-terms-name"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/naming/polish-member-filename"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/naming/technical-name-form"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/variables/hardcoded-server-path"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-attribution"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/commit-message-form"
)
