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
