<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-502-deserialization

## Reguła
Kod deserializuje dane niebezpieczną funkcją — podatność CWE-502.

## Źródło
CWE-502: Deserialization of Untrusted Data; OWASP Top 10 2021
A08:2021-Software and Data Integrity Failures.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Python, JavaScript, TypeScript, Ruby, PHP.
Waga: `error`. Tryb domyślny: `warn`.
