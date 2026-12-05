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

// AccountDirectory is the name of the directory of the account danaco-official inside a project or a group of projects.
const AccountDirectory = "danaco-official"

// ReferenceDirectory is the name of the local comparison material of a project: untracked, without a remote, outside the naming and header rules.
const ReferenceDirectory = "reference"

// IsProject reports whether the directory is a project: it holds repository/ or repositories/.
func IsProject(dir string) bool {
	return isDir(filepath.Join(dir, "repository")) || isDir(filepath.Join(dir, "repositories"))
}

// IsGroup reports whether the directory is a group of projects: it is not a project itself and holds at least one project directory.
func IsGroup(dir string) bool {
	if IsProject(dir) {
		return false
	}
	for _, entry := range Entries(dir) {
		if entry.IsDir() && entry.Name() != AccountDirectory && IsProject(filepath.Join(dir, entry.Name())) {
			return true
		}
	}
	return false
}

// Project returns the project directory when the event path is a direct child of the projects root of the manifest or a project inside a group of
// projects (<root>/<group>/<project>); a group directory itself is not a project.
func Project(ctx *module.Context) (string, bool) {
	if ctx.Manifest == nil || ctx.Event.Object.Path == "" {
		return "", false
	}
	path := filepath.Clean(ctx.Event.Object.Path)
	root := filepath.Clean(ctx.Manifest.Paths.Projects)
	parent := filepath.Dir(path)
	if parent == root {
		return path, !IsGroup(path)
	}
	if filepath.Dir(parent) == root && IsGroup(parent) && filepath.Base(path) != AccountDirectory {
		return path, true
	}
	return "", false
}

// InReference reports whether the path lies in the directory reference/ of a project or of a project of a group.
func InReference(projects, path string) bool {
	rel, err := filepath.Rel(filepath.Clean(projects), filepath.Clean(path))
	if err != nil || strings.HasPrefix(rel, "..") {
		return false
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) < 2 {
		return false
	}
	if IsGroup(filepath.Join(projects, parts[0])) {
		return len(parts) >= 3 && parts[2] == ReferenceDirectory
	}
	return parts[1] == ReferenceDirectory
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
