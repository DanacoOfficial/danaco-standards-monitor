<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# code-text.go-error-ignored

## Reguła
Kod Go ignoruje zwrócony błąd (`_ =`, `defer file.Close()` bez recovery) —
Go Code Review Comments i Effective Go.

## Źródło
Go Code Review Comments (https://go.dev/wiki/CodeReviewComments);
Effective Go (https://go.dev/doc/effective_go#errors).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go. Waga: `warning`. Tryb domyślny: `warn`.
