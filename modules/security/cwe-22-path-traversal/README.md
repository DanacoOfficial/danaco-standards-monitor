<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-22-path-traversal

## Reguła
Kod otwiera plik ze ścieżką z zewnętrznego wejścia bez normalizacji —
podatność CWE-22 Path Traversal.

## Źródło
CWE-22: Improper Limitation of a Pathname to a Restricted Directory
(https://cwe.mitre.org/data/definitions/22.html); OWASP Top 10 2021
A01:2021-Broken Access Control; OWASP ASVS 4.0.3 V12.3.4.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript,
PHP. Waga: `error`. Tryb domyślny: `warn`.
