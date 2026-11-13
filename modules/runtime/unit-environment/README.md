# runtime.unit-environment

## Reguła
Jednostka systemd nie wpisuje sekretów wprost w `Environment=` i ma `EnvironmentFile=`
ścieżką bezwzględną spoza drzewa projektu.

## Źródło
systemd.exec(5) sekcje `Environment=` i `EnvironmentFile=`; systemd.unit(5) Variable expansion.
Pliki sekretów w `/etc/danaco/secrets/<projekt>/` (zasada rozdziału sekretów Danaco z commita 4a7706e: sekrety nie w repozytorium).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `error`. Tryb domyślny: `warn`.
