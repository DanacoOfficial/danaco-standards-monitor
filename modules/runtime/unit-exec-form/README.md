# runtime.unit-exec-form

## Reguła
Wartości `ExecStart`, `ExecStartPre`, `ExecStartPost`, `ExecStop`, `ExecReload` jednostki systemd zaczynają się
od ścieżki bezwzględnej. Prefiksy sterujące systemd (`-`, `@`, `+`, `!`, `:`) są dopuszczone przed ścieżką.

## Źródło
Standard jednostek systemd Danaco; wymóg systemd.service(5) (wartości Exec* są ścieżkami bezwzględnymi).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `error`. Tryb domyślny: `block`.
