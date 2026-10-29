// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package classify

import (
	"testing"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/event"
)

func TestFileType(t *testing.T) {
	cases := []struct {
		path, content string
		want          FileType
	}{
		{"/a/main.go", "", Go},
		{"/a/README.md", "", Markdown},
		{"/a/check", "#!/usr/bin/env python3\nprint(1)\n", Python},
		{"/a/run", "#!/bin/bash\necho\n", Shell},
		{"/a/tool", "#!/usr/bin/python3.12 -I\n", Python},
		{"/a/data.bin", "", Other},
		{"/a/danaco.service", "", Systemd},
	}
	for _, c := range cases {
		content := c.content
		ev := &event.Event{Action: event.FileWrite, Object: event.Object{Kind: event.KindFile, Path: c.path, Content: &content}}
		if got := Of(ev).FileType; got != c.want {
			t.Errorf("%s: %q, oczekiwano %q", c.path, got, c.want)
		}
	}
}

func TestGitActions(t *testing.T) {
	cases := map[string][]event.Action{
		`git commit -m "x"`:                            {event.GitCommit},
		`cd /a && git add . && git commit -qm x`:       {event.GitCommit},
		`sudo -n git -c user.name=X commit -F -`:       {event.GitCommit},
		`git -C /repo push origin main`:                {event.GitPush},
		`git commit -m a && git push`:                  {event.GitCommit, event.GitPush},
		`git log --oneline`:                            nil,
		`echo "git committed" > notes.txt`:             nil,
		`ssh host 'cd /r && git status'`:               nil,
		`git --no-pager -c core.pager=cat commit -m x`: {event.GitCommit},
	}
	for command, want := range cases {
		got := GitActions(command)
		if len(got) != len(want) {
			t.Errorf("%q: %v, oczekiwano %v", command, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%q: %v, oczekiwano %v", command, got, want)
			}
		}
	}
}
