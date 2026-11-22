<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-79-xss

## Reguła
Kod wstrzykuje treść do HTML bez odkażania — podatność CWE-79 Cross-site Scripting.

## Źródło
CWE-79: Improper Neutralization of Input During Web Page Generation
(https://cwe.mitre.org/data/definitions/79.html); OWASP Top 10 2021
A03:2021-Injection; OWASP ASVS 4.0.3 V5.3.3 Output encoding.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla JavaScript, TypeScript, Go, Python,
PHP, HTML. Waga: `error`. Tryb domyślny: `warn`.
