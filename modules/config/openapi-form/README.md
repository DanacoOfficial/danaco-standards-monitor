<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.openapi-form

## Reguła
Plik OpenAPI (openapi.yaml, openapi.json) ma pole `openapi` w wersji 3.0.x
lub 3.1.x oraz `info.title` i `info.version`.

## Źródło
OpenAPI Specification 3.1.0 (https://spec.openapis.org/oas/v3.1.0).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla YAML, JSON. Waga: `warning`. Tryb domyślny: `warn`.
