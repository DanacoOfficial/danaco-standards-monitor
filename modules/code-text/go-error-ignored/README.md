# code-text.go-error-ignored

## Reguła
Kod Go ignoruje zwrócony błąd (`_ =`, `defer file.Close()` bez recovery) —
Go Code Review Comments i Effective Go.

## Źródło
Go Code Review Comments (https://go.dev/wiki/CodeReviewComments);
Effective Go (https://go.dev/doc/effective_go#errors).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go. Waga: `warning`. Tryb domyślny: `warn`.
