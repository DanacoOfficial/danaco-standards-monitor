# security.cwe-287-weak-authentication

## Reguła
Kod używa słabego hashu (md5/sha1 na haśle), porównania przez `==`, hardcoded
sekretu sesji albo JWT `alg=none` — podatność CWE-287.

## Źródło
CWE-287: Improper Authentication; OWASP Top 10 2021 A07; OWASP ASVS 4.0.3 V2.4.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript, PHP, Ruby.
Waga: `error`. Tryb domyślny: `warn`.
