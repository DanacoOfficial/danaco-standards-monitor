<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# runtime.unit-exec-form

## Reguła
Wartości `ExecStart`, `ExecStartPre`, `ExecStartPost`, `ExecStop`, `ExecReload` jednostki systemd zaczynają się
od ścieżki bezwzględnej. Prefiksy sterujące systemd (`-`, `@`, `+`, `!`, `:`) są dopuszczone przed ścieżką.

## Źródło
Standard jednostek systemd Danaco; wymóg systemd.service(5) (wartości Exec* są ścieżkami bezwzględnymi).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `error`. Tryb domyślny: `block`.
