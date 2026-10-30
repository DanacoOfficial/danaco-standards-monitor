# config.openapi-form

## Reguła
Plik OpenAPI (openapi.yaml, openapi.json) ma pole `openapi` w wersji 3.0.x
lub 3.1.x oraz `info.title` i `info.version`.

## Źródło
OpenAPI Specification 3.1.0 (https://spec.openapis.org/oas/v3.1.0).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla YAML, JSON. Waga: `warning`. Tryb domyślny: `warn`.
