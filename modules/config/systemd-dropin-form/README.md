# config.systemd-dropin-form

## Reguła
Plik w katalogu drop-in jednostki systemd (`<jednostka>.<rozszerzenie>.d/`) ma rozszerzenie `.conf` i zawiera
co najmniej jedną sekcję w nawiasach kwadratowych.

## Źródło
systemd.unit(5).

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `warning`. Tryb domyślny: `warn`.
