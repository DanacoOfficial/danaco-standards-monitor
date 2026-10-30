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
