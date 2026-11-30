<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.json-schema-id

## Reguła
Plik `.schema.json` zawiera pole `"$schema"` ze wskazaniem wersji specyfikacji JSON Schema (np.
`https://json-schema.org/draft/2020-12/schema`).

## Źródło
JSON Schema (draft 2020-12).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików JSON. Waga: `warning`. Tryb domyślny: `warn`.
