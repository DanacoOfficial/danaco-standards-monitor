# access.kernel-write

Blokuje zapis plików parametrów jądra Linuksa agentowi i każdemu kontu spoza ról `official` i `service`.

Pokrywane ścieżki:
- `/proc/sys/`
- `/sys/kernel/`
- `/sys/fs/`
- `/etc/sysctl.conf`
- `/etc/sysctl.d/`

Tryb domyślny: `block`.
