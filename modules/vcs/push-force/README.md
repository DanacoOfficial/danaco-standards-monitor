<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# vcs.push-force

## Reguła
Polecenie `git push` z opcją `--force` (albo `-f`) używa jednoczesnego zabezpieczenia `--force-with-lease`
(opcjonalnie `--force-if-includes`). Nadpisanie gałęzi bez sprawdzenia jest zabronione.

## Źródło
Standard git w Danaco: ochrona gałęzi przed nadpisaniem bez sprawdzenia (opcja --force-with-lease w git 2.30+).

## Działanie
Wyzwalacze: `git.push`, `shell.command`. Waga: `error`. Tryb domyślny: `block`.
