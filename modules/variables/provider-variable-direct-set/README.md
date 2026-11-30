<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# variables.provider-variable-direct-set

## Reguła
Zmienne dostawcy modelu AI (`CLAUDE_*`, `ANTHROPIC_*`, `OPENAI_*`, `GOOGLE_API_KEY`,
`GEMINI_API_KEY`, `MISTRAL_API_KEY`, `CO_API_KEY`, `HF_TOKEN`) nie są ustawiane
wprost w poleceniu powłoki. Dopuszczone wyłącznie referencje do istniejących
zmiennych (`$VAR`, `"$VAR"`, `${VAR}`).

## Źródło
Twelve-Factor App III Config — konfiguracja w zmiennych środowiska systemu,
nie w kodzie ani w literałach poleceń.

## Działanie
Wyzwalacze: `shell.command`. Waga: `error`. Tryb domyślny: `warn`.
