<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-287-weak-authentication

## Reguła
Kod używa słabego hashu (md5/sha1 na haśle), porównania przez `==`, hardcoded
sekretu sesji albo JWT `alg=none` — podatność CWE-287.

## Źródło
CWE-287: Improper Authentication; OWASP Top 10 2021 A07; OWASP ASVS 4.0.3 V2.4.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript, PHP, Ruby.
Waga: `error`. Tryb domyślny: `warn`.
