<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-918-ssrf

## Reguła
Kod wywołuje HTTP z URL budowanym z zewnętrznego wejścia — podatność CWE-918 SSRF.

## Źródło
CWE-918: Server-Side Request Forgery (SSRF); OWASP Top 10 2021 A10:2021-SSRF.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript, PHP.
Waga: `error`. Tryb domyślny: `warn`.
