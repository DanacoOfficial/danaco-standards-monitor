# vcs.push-force

## Reguła
Polecenie `git push` z opcją `--force` (albo `-f`) używa jednoczesnego zabezpieczenia `--force-with-lease`
(opcjonalnie `--force-if-includes`). Nadpisanie gałęzi bez sprawdzenia jest zabronione.

## Źródło
Standard git w Danaco: ochrona gałęzi przed nadpisaniem bez sprawdzenia (opcja --force-with-lease w git 2.30+).

## Działanie
Wyzwalacze: `git.push`, `shell.command`. Waga: `error`. Tryb domyślny: `block`.
