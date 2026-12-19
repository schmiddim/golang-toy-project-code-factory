#!/bin/sh
# Lokale Sessions ändern hier keine Dateien, das macht der Agent der Code Factory.
# CODE_FACTORY_SANDBOX setzt das Image der Factory, CODE_FACTORY_LOCAL=1 ist die
# bewusste Ausnahme, zum Beispiel für Änderungen unter .github/.
[ -n "$CODE_FACTORY_SANDBOX$CODE_FACTORY_LOCAL" ] && exit 0
echo "Dateien in diesem Repo ändert nur die Code Factory. Beauftrage den Agent kagent/go-toy-project über den MCP-Server code-factory (siehe AGENTS.md). Umgehe die Sperre nicht über die Shell." >&2
exit 2
