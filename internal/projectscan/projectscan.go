// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package projectscan holds the helpers shared by the modules that check project directories, releases and repositories.
package projectscan

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/module"
	"github.com/DanacoGroup/danaco-standards-monitor/internal/probe"
)

// ReleaseID matches <RRRRMMDD-GGMMSS>-<commit> (standard 2.2).
var ReleaseID = regexp.MustCompile(`^(\d{8})-(\d{6})-[0-9a-f]{7,40}$`)

// Project returns the project directory when the event path is a direct child of the projects root of the manifest.
func Project(ctx *module.Context) (string, bool) {
	if ctx.Manifest == nil || ctx.Event.Object.Path == "" {
		return "", false
	}
	path := filepath.Clean(ctx.Event.Object.Path)
	if filepath.Dir(path) != filepath.Clean(ctx.Manifest.Paths.Projects) {
		return "", false
	}
	return path, true
}

// Repositories returns the repository directories of a project: repository/ or repositories/<name>/.
func Repositories(project string) []string {
	var found []string
	if isDir(filepath.Join(project, "repository")) {
		found = append(found, filepath.Join(project, "repository"))
	}
	for _, entry := range Entries(filepath.Join(project, "repositories")) {
		if entry.IsDir() {
			found = append(found, filepath.Join(project, "repositories", entry.Name()))
		}
	}
	return found
}

// Entries lists a directory ordered by name; an unreadable or absent directory gives no entries.
func Entries(dir string) []os.DirEntry {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// IsSymlink reports whether the path is a symbolic link.
func IsSymlink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

// ResolvesTo returns the existing directory a link points to.
func ResolvesTo(link string) (string, bool) {
	target, err := filepath.EvalSymlinks(link)
	if err != nil {
		return "", false
	}
	return target, isDir(target)
}

// Relative returns the path relative to the base for messages.
func Relative(base, path string) string {
	if rel, err := filepath.Rel(base, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return path
}

// Stat returns file information; it exists so that modules read the file system through one place.
func Stat(path string) (os.FileInfo, error) { return os.Stat(path) }

var githubRemote = regexp.MustCompile(`github\.com[:/]([A-Za-z0-9._-]+/[A-Za-z0-9._-]+?)(?:\.git)?/?$`)

// GitHubName returns owner/name of the origin remote of the repository directory; empty when origin is not on GitHub.
func GitHubName(source probe.Probe, repository string) (string, error) {
	url, err := source.Git(repository, "remote", "get-url", "origin")
	if err != nil {
		return "", fmt.Errorf("brak zdalnego repozytorium origin: %w", err)
	}
	match := githubRemote.FindStringSubmatch(strings.TrimSpace(url))
	if match == nil {
		return "", nil
	}
	return match[1], nil
}
