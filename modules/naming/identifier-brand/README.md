# naming.identifier-brand

## Reguła
Identyfikator w kodzie nie zawiera członu z nazwą dostawcy modeli ani produktu modeli: `claude`, `anthropic`,
`openai`, `gpt`, `chatgpt`, `cohere`, `mistral`, `gemini`, `bard`, `copilot`, `codestral`.

## Źródło
Standard nazw Danaco: nazwa opisuje funkcję, nie dostawcę; nazwy dostawców znajdują się w konfiguracji bramy.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń na plik.
