# lifecycle.secrets-location

## Reguła
Plik o nazwie wskazującej na sekret (`secrets`, `secret`, `credentials`, `credential`, `password`, `haslo`,
`token`, `api-key`, `api_key`, `private-key`, `private_key`) jest zapisywany wyłącznie w `paths.secrets`
z manifestu serwera.

## Źródło
Zasada rozdziału sekretów Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Wymaga manifestu. Waga: `error`. Tryb domyślny: `warn`.
