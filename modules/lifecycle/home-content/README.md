# lifecycle.home-content

## Reguła
Zapis w katalogu domowym konta (katalog pod `paths.users` z manifestu) odbywa się wyłącznie w jednym ze znanych
podkatalogów: `files/`, `.ssh/`, `config/`, `sessions/`, `memory/`, `previews/`, `plugins/`, `skills/`.

## Źródło
Zasada katalogu domowego Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Wymaga manifestu. Waga: `warning`. Tryb domyślny: `warn`.
