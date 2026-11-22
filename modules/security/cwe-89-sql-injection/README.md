<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-89-sql-injection

## Reguła
Kod buduje zapytanie SQL konkatenacją ciągu znaków albo interpolacją — podatność
CWE-89 SQL Injection.

## Źródło
CWE-89: Improper Neutralization of Special Elements used in an SQL Command
(https://cwe.mitre.org/data/definitions/89.html); OWASP Top 10 2021 A03:2021-Injection;
OWASP ASVS 4.0.3 V5.3.4 Parameterized queries.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript,
Ruby, PHP. Waga: `error`. Tryb domyślny: `warn`.
