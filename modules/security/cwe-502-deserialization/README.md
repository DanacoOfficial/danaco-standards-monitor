# security.cwe-502-deserialization

## Reguła
Kod deserializuje dane niebezpieczną funkcją — podatność CWE-502.

## Źródło
CWE-502: Deserialization of Untrusted Data; OWASP Top 10 2021
A08:2021-Software and Data Integrity Failures.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Python, JavaScript, TypeScript, Ruby, PHP.
Waga: `error`. Tryb domyślny: `warn`.
