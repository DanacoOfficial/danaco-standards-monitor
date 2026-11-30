<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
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
