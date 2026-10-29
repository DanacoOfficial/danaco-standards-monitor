# code-text.comment-length

## Reguła
Pojedynczy komentarz (blok komentarza albo ciąg komentarzy wierszowych w sąsiednich wierszach) ma najwyżej 350
znaków tekstu.

## Źródło
Skill `engineering-discipline` (reguły kodu produkcyjnego Danaco).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `block`.
