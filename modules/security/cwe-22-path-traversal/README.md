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
