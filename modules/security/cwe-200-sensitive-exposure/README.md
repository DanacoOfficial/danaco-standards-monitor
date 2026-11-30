<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-200-sensitive-exposure

## Reguła
Kod loguje wartość sekretu albo zwraca stacktrace klientowi — podatność CWE-200.

## Źródło
CWE-200: Exposure of Sensitive Information to an Unauthorized Actor;
OWASP Top 10 2021 A05:2021-Security Misconfiguration; OWASP ASVS 4.0.3 V7.4.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript.
Waga: `error`. Tryb domyślny: `warn`.
