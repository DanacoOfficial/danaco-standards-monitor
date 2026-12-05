// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package probe supplies modules with data that needs a program or the network: git, GitHub and open files of processes.
// Modules never start programs themselves; the command line injects System, tests inject Fake.
package probe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Probe is the read-only data source of modules that check repositories, GitHub and running processes.
type Probe interface {
	// Git runs a read-only git command in the directory and returns its standard output.
	Git(dir string, args ...string) (string, error)
	// GitHub reads one GitHub API endpoint (GET) and returns the JSON body.
	GitHub(endpoint string) ([]byte, error)
	// OpenPaths returns paths held open or used as working directory by running processes.
	OpenPaths() ([]string, error)
	// Now returns the current time.
	Now() time.Time
}

const commandTimeout = 30 * time.Second

// System is the real probe: git and gh from PATH, process data from /proc.
type System struct{}

func (System) Git(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	full := append([]string{"-c", "safe.directory=" + dir, "-C", dir}, args...)
	command := exec.CommandContext(ctx, "git", full...)
	command.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	out, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

func (System) GitHub(endpoint string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gh", "api", endpoint).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("gh api %s: %s", endpoint, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("gh api %s: %w", endpoint, err)
	}
	return out, nil
}

func (System) OpenPaths() ([]string, error) {
	var paths []string
	for _, pattern := range []string{"/proc/[0-9]*/fd/*", "/proc/[0-9]*/cwd"} {
		links, _ := filepath.Glob(pattern)
		for _, link := range links {
			if target, err := os.Readlink(link); err == nil && strings.HasPrefix(target, "/") {
				paths = append(paths, target)
			}
		}
	}
	return paths, nil
}

func (System) Now() time.Time { return time.Now() }

// Fake is the test probe: answers come from tables keyed by the arguments joined with spaces.
type Fake struct {
	GitOutputs    map[string]string          `json:"git"`
	GitHubOutputs map[string]json.RawMessage `json:"github"`
	Open          []string                   `json:"open"`
	Time          string                     `json:"now"`
}

func (f *Fake) Git(_ string, args ...string) (string, error) {
	key := strings.Join(args, " ")
	if out, ok := f.GitOutputs[key]; ok {
		return out, nil
	}
	return "", fmt.Errorf("brak danych próbnych dla git %s", key)
}

func (f *Fake) GitHub(endpoint string) ([]byte, error) {
	if out, ok := f.GitHubOutputs[endpoint]; ok {
		return out, nil
	}
	return nil, fmt.Errorf("brak danych próbnych dla %s", endpoint)
}

func (f *Fake) OpenPaths() ([]string, error) { return f.Open, nil }

func (f *Fake) Now() time.Time {
	if parsed, err := time.Parse(time.RFC3339, f.Time); err == nil {
		return parsed
	}
	return time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
}
