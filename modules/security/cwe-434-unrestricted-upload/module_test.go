// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

package cwe434unrestrictedupload

import (
	"testing"

	"github.com/DanacoGroup/danaco-standards-monitor/internal/moduletest"
)

func TestExamples(t *testing.T) { moduletest.Run(t, rule{}) }
