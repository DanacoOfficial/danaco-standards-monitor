// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package verdict defines findings, effects and the dsm.verdict/1 output.
package verdict

const Schema = "dsm.verdict/1"

type Severity string

const (
	Info    Severity = "info"
	Warning Severity = "warning"
	Error   Severity = "error"
)

// Effect is the mode applied to a finding after manifest overrides.
type Effect string

const (
	Off     Effect = "off"
	Observe Effect = "observe"
	Warn    Effect = "warn"
	Block   Effect = "block"
)

func ValidEffect(e Effect) bool {
	switch e {
	case Off, Observe, Warn, Block:
		return true
	}
	return false
}

type Decision string

const (
	Allow     Decision = "allow"
	WarnOnly  Decision = "warn"
	BlockDown Decision = "block"
)

type Location struct {
	Path string `json:"path,omitempty"`
	Line int    `json:"line"`
}

type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Effect   Effect   `json:"effect"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix,omitempty"`
	Location Location `json:"location"`
}

type Skipped struct {
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

type ManifestState struct {
	Loaded bool   `json:"loaded"`
	Server string `json:"server,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Verdict struct {
	Schema     string        `json:"schema"`
	Decision   Decision      `json:"decision"`
	Findings   []Finding     `json:"findings"`
	Skipped    []Skipped     `json:"skipped,omitempty"`
	ModulesRun int           `json:"modules_run"`
	DurationMS int64         `json:"duration_ms"`
	Manifest   ManifestState `json:"manifest"`
}

// Decide returns block when any finding blocks, warn when any warns, otherwise allow.
func Decide(findings []Finding) Decision {
	decision := Allow
	for _, f := range findings {
		switch f.Effect {
		case Block:
			return BlockDown
		case Warn:
			decision = WarnOnly
		}
	}
	return decision
}

func ExitCode(d Decision) int {
	switch d {
	case WarnOnly:
		return 1
	case BlockDown:
		return 2
	}
	return 0
}

// ExitError is returned for invalid input, manifest or program failure.
const ExitError = 3
