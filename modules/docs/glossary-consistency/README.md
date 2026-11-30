<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# docs.glossary-consistency

## Reguła
Pliki `glossary.md`, `slownik.md`, `slownik-pojec.md`, `glossary-entries.md` mają
unikalne nagłówki terminów (`## termin` lub `### termin`) oraz unikalne wpisy listy
(`- **termin** —`).

## Źródło
ISO/IEC/IEEE 29148:2018 Systems and software engineering — Life cycle processes —
Requirements engineering, rozdział 5.2.5 Glossary / Vocabulary.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Markdown. Waga: `warning`. Tryb domyślny: `warn`.
