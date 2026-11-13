// © 2025-2026 Danaco Holding Group Sp. z o.o. — wszelkie prawa zastrzeżone.
// SPDX-License-Identifier: proprietary

// Package spdx holds the SPDX License List for identifier validation.
package spdx

const ListVersion = "3.24.0"

var known = map[string]bool{
	"0BSD": true, "AFL-2.1": true, "AFL-3.0": true, "AGPL-3.0-only": true,
	"AGPL-3.0-or-later": true, "Apache-1.1": true, "Apache-2.0": true,
	"Artistic-2.0": true, "BSD-1-Clause": true, "BSD-2-Clause": true,
	"BSD-2-Clause-Patent": true, "BSD-3-Clause": true, "BSD-3-Clause-Clear": true,
	"BSD-4-Clause": true, "BSL-1.0": true, "BUSL-1.1": true, "CC-BY-3.0": true,
	"CC-BY-4.0": true, "CC-BY-NC-3.0": true, "CC-BY-NC-4.0": true,
	"CC-BY-NC-SA-4.0": true, "CC-BY-ND-4.0": true, "CC-BY-SA-3.0": true,
	"CC-BY-SA-4.0": true, "CC0-1.0": true, "CDDL-1.0": true, "CDDL-1.1": true,
	"CDLA-Permissive-2.0": true, "CDLA-Sharing-1.0": true, "CPL-1.0": true,
	"ECL-2.0": true, "EFL-2.0": true, "EPL-1.0": true, "EPL-2.0": true,
	"EUPL-1.1": true, "EUPL-1.2": true, "GFDL-1.3-only": true,
	"GFDL-1.3-or-later": true, "GPL-2.0-only": true, "GPL-2.0-or-later": true,
	"GPL-3.0-only": true, "GPL-3.0-or-later": true, "HPND": true,
	"IPL-1.0": true, "ISC": true, "JSON": true, "LGPL-2.0-only": true,
	"LGPL-2.0-or-later": true, "LGPL-2.1-only": true, "LGPL-2.1-or-later": true,
	"LGPL-3.0-only": true, "LGPL-3.0-or-later": true, "LGPLLR": true,
	"LPL-1.02": true, "LPPL-1.3c": true, "MIT": true, "MIT-0": true,
	"MIT-Modern-Variant": true, "MPL-1.1": true, "MPL-2.0": true, "MS-PL": true,
	"MS-RL": true, "NCSA": true, "ODbL-1.0": true, "ODC-By-1.0": true,
	"OFL-1.1": true, "OSL-3.0": true, "PHP-3.01": true, "PostgreSQL": true,
	"Python-2.0": true, "Ruby": true, "SGI-B-2.0": true, "SISSL": true,
	"Sleepycat": true, "TU-Berlin-1.0": true, "UCL-1.0": true, "UPL-1.0": true,
	"Unicode-3.0": true, "Unicode-DFS-2016": true, "Unlicense": true,
	"Vim": true, "W3C": true, "WTFPL": true, "X11": true, "XFree86-1.1": true,
	"Zlib": true, "ZPL-2.1": true,
	"proprietary": true,
	"UNLICENSED":  true,
}

func IsKnown(id string) bool {
	return known[id]
}
