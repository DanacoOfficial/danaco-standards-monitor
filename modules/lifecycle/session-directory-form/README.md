# lifecycle.session-directory-form

## Reguła
Katalog sesji pod `paths.users/<konto>/<konto>/sessions/` ma ścieżkę w formacie
`danaco-<projekt>/<RRRR-MM-DD>-<identyfikator>/`, gdzie identyfikator ma co najmniej 6 znaków alfanumerycznych.

## Źródło
Zasada sesji Danaco.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Wymaga manifestu. Waga: `warning`. Tryb domyślny: `warn`.
