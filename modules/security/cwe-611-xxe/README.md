<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-611-xxe

## Reguła
Kod parsuje XML bez wyłączenia zewnętrznych encji — podatność CWE-611 XXE.

## Źródło
CWE-611: Improper Restriction of XML External Entity Reference; OWASP Top 10
A05:2021-Security Misconfiguration; OWASP ASVS 4.0.3 V5.5.2.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Python, PHP, Ruby, JavaScript, TypeScript.
Waga: `error`. Tryb domyślny: `warn`.
