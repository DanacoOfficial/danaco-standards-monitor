<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# runtime.unit-hardening-minimum

## Reguła
Jednostka `.service` z sekcją `[Service]` ustawia co najmniej jedną z opcji hardeningu: `ProtectSystem`,
`ProtectHome`, `PrivateTmp`, `PrivateDevices`, `NoNewPrivileges`, `ProtectKernelModules`, `ProtectKernelTunables`,
`ProtectControlGroups`, `RestrictAddressFamilies`, `CapabilityBoundingSet`.

## Źródło
Standard jednostek systemd Danaco (zestaw minimum hardeningu usługi produkcyjnej); `systemd.exec(5)`.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
