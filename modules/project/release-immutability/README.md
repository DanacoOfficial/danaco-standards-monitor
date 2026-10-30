# project.release-immutability

## Reguła
Pliki w katalogu wydania `releases/<identyfikator>/` nie są modyfikowane po
utworzeniu. Dozwolone jest wyłącznie zapisanie nowego pliku (bez `previous_content`);
`FileEdit`, nadpisanie z `previous_content` oraz `FileDelete` są naruszeniem.

## Źródło
Semantic Versioning 2.0.0 sekcje 2 i 10; konwencje OSS niemutowalności wydań:
PyPI, Maven Central, npm, GitHub Releases, OCI Distribution Spec.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `warn`.
