<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-78-command-injection

## Reguła
Kod uruchamia polecenie powłoki z konkatenacją ciągu znaków, podstawieniem
albo flagą `shell=True` — podatność CWE-78 OS Command Injection.

## Źródło
CWE-78: Improper Neutralization of Special Elements used in an OS Command
(https://cwe.mitre.org/data/definitions/78.html); OWASP Top 10 2021 A03:2021-Injection.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript,
Ruby, PHP. Waga: `error`. Tryb domyślny: `warn`.
