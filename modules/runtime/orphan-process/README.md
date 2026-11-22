<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# runtime.orphan-process

## Reguła
Shell command uruchamia program w tle (`&`) bez `wait` ani `disown`, albo
`nohup <cmd> &` bez przekierowania wyjścia. Monitor zgłasza takie wywołania.

## Źródło
POSIX.1-2024 wait(2), waitpid(2), nohup(1); systemd.service(5) sekcje `Type=`
i `Restart=` dla usług długotrwałych.

## Działanie
Wyzwalacze: `shell.command`. Waga: `warning`. Tryb domyślny: `warn`.
