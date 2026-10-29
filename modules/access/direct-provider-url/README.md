# access.direct-provider-url

## Reguła
Kod nie zawiera adresów dostawców modeli AI: `anthropic.com`, `openai.com`, `generativelanguage.googleapis.com`,
`cohere.ai`, `mistral.ai`, `openrouter.ai`, `together.ai`, `fireworks.ai`. Wywołania modeli przechodzą wyłącznie
przez bramę API opisaną w manifeście serwera. Przy edycji ustaleniem jest wyłącznie wzrost liczby wystąpień.

## Źródło
Zasada izolacji modelu Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu, JSON, YAML, TOML. Waga: `error`. Tryb domyślny: `block`.
Najwyżej 3 ustalenia na plik.
