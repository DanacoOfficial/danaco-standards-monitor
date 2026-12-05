// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package all

import (
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/agent-control/write-outside-zones"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/lifecycle/stale-temporary-files"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/environment-pointers"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/layer1-copy"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/projects-root"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/release-layout"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/release-retention"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/repository-state"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/root-entries"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/work-branches"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/worktrees"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/project/write-outside-repository"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/github-branches"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/github-dependabot-alerts"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/github-main-checks"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/github-properties"
	_ "github.com/DanacoGroup/danaco-standards-monitor/modules/vcs/github-rulesets"
)
