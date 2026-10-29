# config.unit-user-group

## Reguła
Jednostka `.service` z sekcją `[Service]` i wartością Type inną niż `oneshot` ma pola `User=` i `Group=`.

## Źródło
Standard jednostek Danaco: usługa stale działająca pracuje jako wyznaczone konto, nie jako root.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `error`. Tryb domyślny: `warn`.
