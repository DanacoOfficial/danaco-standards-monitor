# config.timer-unit-reference

## Reguła
Timer `.timer` z sekcją `[Timer]` ma klucz wyzwolenia (`OnCalendar=`, `OnBootSec=`, `OnActiveSec=`, …) albo klucz
`Unit=` wskazujący jednostkę aktywowaną.

## Źródło
systemd.timer(5).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
