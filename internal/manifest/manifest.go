// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package manifest loads and validates the dsm.manifest/1 server manifest.
package manifest

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/verdict"
)

const Schema = "dsm.manifest/1"

// EnvPath names the variable read when no --manifest parameter is given.
const EnvPath = "DANACO_STANDARDS_MONITOR_MANIFEST"

//go:embed schema.json
var SchemaJSON []byte

type Server struct {
	Name             string   `json:"name"`
	Root             string   `json:"root"`
	Peers            []string `json:"peers"`
	PeerRoots        []string `json:"peer_roots"`
	ProvidesPrograms bool     `json:"provides_programs"`
}

type Paths struct {
	ConfigRepo      string `json:"config_repo"`
	Services        string `json:"services"`
	Users           string `json:"users"`
	Projects        string `json:"projects"`
	Cache           string `json:"cache"`
	Trash           string `json:"trash"`
	Programs        string `json:"programs,omitempty"`
	Secrets         string `json:"secrets"`
	SessionsPattern string `json:"sessions_pattern"`
}

type WriteZones struct {
	ProjectRoots []string `json:"project_roots"`
	SessionWork  string   `json:"session_work"`
	Temporary    []string `json:"temporary"`
}

type Account struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type CodeCLI struct {
	Version string `json:"version"`
}

type Exception struct {
	Rule     string `json:"rule"`
	PathGlob string `json:"path_glob"`
	Reason   string `json:"reason"`
	Until    string `json:"until"`
}

type Register struct {
	Path string `json:"path"`
}

// ProjectStandard holds the server values of the project standard modules; absent fields mean the module default.
type ProjectStandard struct {
	// Layer1Reference is the directory with the reference copy of tools/standard (layer 1 checks of repositories).
	Layer1Reference string `json:"layer1_reference,omitempty"`
	// TemporaryMaxAgeHours is the age above which an unused file in a temporary zone is reported.
	TemporaryMaxAgeHours int `json:"temporary_max_age_hours,omitempty"`
}

type Manifest struct {
	Schema     string                    `json:"schema"`
	Server     Server                    `json:"server"`
	Paths      Paths                     `json:"paths"`
	WriteZones WriteZones                `json:"write_zones"`
	Accounts   []Account                 `json:"accounts"`
	Groups     []string                  `json:"groups"`
	CodeCLI    CodeCLI                   `json:"code_cli"`
	Network    map[string]string         `json:"network"`
	Rules      map[string]verdict.Effect `json:"rules"`
	Exceptions []Exception               `json:"exceptions"`
	Register   Register                  `json:"register"`
	// ProjectStandard is optional.
	ProjectStandard ProjectStandard `json:"project_standard"`
}

// Load reads and validates a manifest file.
func Load(path string) (*Manifest, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("ścieżka manifestu %q nie jest bezwzględna", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("nie można odczytać manifestu: %w", err)
	}
	return Parse(data)
}

// Parse decodes a manifest; unknown fields are rejected.
func Parse(data []byte) (*Manifest, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var m Manifest
	if err := decoder.Decode(&m); err != nil {
		return nil, fmt.Errorf("nieprawidłowy manifest: %w", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

func (m *Manifest) Validate() error {
	if m.Schema != Schema {
		return fmt.Errorf("nieobsługiwana wersja schematu manifestu %q, oczekiwana %q", m.Schema, Schema)
	}
	if strings.TrimSpace(m.Server.Name) == "" {
		return fmt.Errorf("manifest: brak server.name")
	}
	paths := map[string]string{
		"server.root": m.Server.Root, "paths.config_repo": m.Paths.ConfigRepo, "paths.services": m.Paths.Services,
		"paths.users": m.Paths.Users, "paths.projects": m.Paths.Projects, "paths.cache": m.Paths.Cache,
		"paths.trash": m.Paths.Trash, "paths.secrets": m.Paths.Secrets, "paths.sessions_pattern": m.Paths.SessionsPattern,
		"write_zones.session_work": m.WriteZones.SessionWork,
	}
	for field, value := range paths {
		if !filepath.IsAbs(value) {
			return fmt.Errorf("manifest: pole %s musi być ścieżką bezwzględną, jest %q", field, value)
		}
	}
	lists := map[string][]string{
		"server.peer_roots": m.Server.PeerRoots, "write_zones.project_roots": m.WriteZones.ProjectRoots,
		"write_zones.temporary": m.WriteZones.Temporary,
	}
	for field, values := range lists {
		for _, value := range values {
			if !filepath.IsAbs(value) {
				return fmt.Errorf("manifest: element pola %s musi być ścieżką bezwzględną, jest %q", field, value)
			}
		}
	}
	if m.Paths.Programs != "" && !filepath.IsAbs(m.Paths.Programs) {
		return fmt.Errorf("manifest: pole paths.programs musi być ścieżką bezwzględną")
	}
	if m.ProjectStandard.Layer1Reference != "" && !filepath.IsAbs(m.ProjectStandard.Layer1Reference) {
		return fmt.Errorf("manifest: pole project_standard.layer1_reference musi być ścieżką bezwzględną")
	}
	if m.ProjectStandard.TemporaryMaxAgeHours < 0 {
		return fmt.Errorf("manifest: pole project_standard.temporary_max_age_hours nie może być ujemne")
	}
	if m.Register.Path != "" && !filepath.IsAbs(m.Register.Path) {
		return fmt.Errorf("manifest: pole register.path musi być ścieżką bezwzględną")
	}
	for rule, effect := range m.Rules {
		if !verdict.ValidEffect(effect) {
			return fmt.Errorf("manifest: nieznany tryb %q reguły %q", effect, rule)
		}
	}
	for i, e := range m.Exceptions {
		if e.Rule == "" || e.PathGlob == "" || strings.TrimSpace(e.Reason) == "" {
			return fmt.Errorf("manifest: wyjątek %d wymaga pól rule, path_glob i reason", i+1)
		}
		if _, err := time.Parse(time.DateOnly, e.Until); err != nil {
			return fmt.Errorf("manifest: wyjątek %d ma niepoprawną datę until %q (RRRR-MM-DD)", i+1, e.Until)
		}
	}
	return nil
}

// EffectFor returns the manifest override for a rule: exact identifier first, then group wildcard.
func (m *Manifest) EffectFor(rule string) (verdict.Effect, bool) {
	if m == nil {
		return "", false
	}
	if effect, ok := m.Rules[rule]; ok {
		return effect, true
	}
	if group, _, found := strings.Cut(rule, "."); found {
		if effect, ok := m.Rules[group+".*"]; ok {
			return effect, true
		}
	}
	return "", false
}

// Excepted reports whether a finding at path is covered by an exception valid on the given day.
func (m *Manifest) Excepted(rule, path string, day time.Time) bool {
	if m == nil || path == "" {
		return false
	}
	for _, e := range m.Exceptions {
		if e.Rule != rule {
			continue
		}
		until, err := time.Parse(time.DateOnly, e.Until)
		if err != nil || day.After(until.Add(24*time.Hour)) {
			continue
		}
		if matched, _ := filepath.Match(e.PathGlob, path); matched {
			return true
		}
		if strings.HasSuffix(e.PathGlob, "/**") && strings.HasPrefix(path, strings.TrimSuffix(e.PathGlob, "**")) {
			return true
		}
	}
	return false
}

// AllRoots returns the server root followed by peer roots.
func (m *Manifest) AllRoots() []string {
	if m == nil {
		return nil
	}
	return append([]string{m.Server.Root}, m.Server.PeerRoots...)
}
