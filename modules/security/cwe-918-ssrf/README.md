# security.cwe-918-ssrf

## Reguła
Kod wywołuje HTTP z URL budowanym z zewnętrznego wejścia — podatność CWE-918 SSRF.

## Źródło
CWE-918: Server-Side Request Forgery (SSRF); OWASP Top 10 2021 A10:2021-SSRF.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript, PHP.
Waga: `error`. Tryb domyślny: `warn`.
