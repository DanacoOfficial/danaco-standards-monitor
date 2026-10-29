# config.json-schema-id

## Reguła
Plik `.schema.json` zawiera pole `"$schema"` ze wskazaniem wersji specyfikacji JSON Schema (np.
`https://json-schema.org/draft/2020-12/schema`).

## Źródło
JSON Schema (draft 2020-12).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików JSON. Waga: `warning`. Tryb domyślny: `warn`.
