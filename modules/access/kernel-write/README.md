<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.kernel-write

Blokuje zapis plików parametrów jądra Linuksa agentowi i każdemu kontu spoza ról `official` i `service`.

Pokrywane ścieżki:
- `/proc/sys/`
- `/sys/kernel/`
- `/sys/fs/`
- `/etc/sysctl.conf`
- `/etc/sysctl.d/`

Tryb domyślny: `block`.
