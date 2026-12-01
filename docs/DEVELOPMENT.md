# Desarrollo — agent-failure-inspector

## Estado

El [spike de formatos de trazas](TRACE-FORMATS-SPIKE.md) contiene una prueba de concepto aislada. El núcleo Go inicial del [issue #3](https://github.com/v1kz25/agent-failure-inspector/issues/3) incluye una CLI de comprobación de fixtures. El módulo usa la biblioteca estándar y declara la serie Go 1.27, verificada con Go `1.27.4` en Windows 11 26H2 x64. [Distribución oficial para Windows](https://go.dev/dl/) · [Licencia de Go](https://go.dev/LICENSE).

## Entorno propuesto

- Windows 11; Git, GitHub CLI (`gh`), Codex en desktop/VS Code/CLI.
- Stack en evaluación: Go + SQLite + TypeScript (interfaz web local sólo si el spike lo valida).
- Sin hosting, cuentas de servicios comerciales, API keys ni infraestructura de pago.

## Flujo de trabajo

1. Leer AGENTS.md, roadmap y el issue activo.
2. Crear `feature/<issue>-<nombre>` desde `develop` para una única tarea (Gitflow).
3. Implementar sólo su alcance y tests; revisar dependencias/licencias.
4. Ejecutar y registrar pruebas; comprobar Git diff y la identidad Git.
5. Proponer Pull Request; no fusionarla sin permiso.
6. Actualizar el README únicamente para funciones realmente disponibles.

## Tests y comandos

Desde la raíz del repositorio, `node --test spikes/issue-1/trace-poc.test.mjs spikes/issue-2/divergence.test.mjs` ejecuta las pruebas sintéticas de los spikes de formatos y del [modelo de divergencia](../spikes/issue-2/README.md). Se verificó con Node.js `26.13.1` en Windows 11, sin paquetes externos.

En una sesión de PowerShell con el SDK Go disponible:

```powershell
$env:GOTOOLCHAIN = 'local'
$env:GOPROXY = 'off'
$env:GOSUMDB = 'off'
go test -count=1 ./...
go vet ./...
Get-Content -Raw -Encoding UTF8 spikes/issue-1/fixtures/codex-ok.jsonl.fixture |
    go run ./cmd/agent-failure-inspector check-fixture
```

`check-fixture` lee los bytes suministrados por stdin y cuenta objetos JSON separados por línea. Acepta LF y CRLF, omite líneas en blanco y exige al menos un objeto. En el primer error, devuelve código `1` y un mensaje sin contenido de entrada. Los argumentos incorrectos devuelven `2`. Los límites son 1 MiB, 10 000 líneas físicas y 64 KiB por línea sin contar su terminador. La validación se limita a UTF-8 y estructura JSONL. La identificación de productores corresponde a los adaptadores del issue #4.

En la verificación del núcleo pasaron `go test -count=1 ./...`, `go vet ./...` y `go build -trimpath` del comando. El ejecutable devolvió 5 objetos para el fixture Codex y 4 para el Claude. Rechazó una entrada malformada con código `1` sin mostrar el contenido. Se usó el ZIP oficial de Go con SHA-256 verificado, cachés temporales y telemetría del SDK desactivada para la comprobación.

## Gitflow

- `main`: versiones estables; rama predeterminada. No trabajar directamente en ella después de la preparación inicial.
- `develop`: integración de la próxima versión; punto de partida de tareas y spikes.
- `feature/<issue>-<nombre>`: una tarea pequeña o spike del issue activo, creada desde `develop`; PR hacia `develop`. No avanzar al siguiente issue.
- `release/<version>`: estabilización de una versión desde `develop`; solo correcciones, pruebas y documentación. PR hacia `main` y sincronización posterior hacia `develop` mediante otra PR.
- `hotfix/<issue>-<nombre>`: corrección urgente de una versión publicada, desde `main`; PR hacia `main` y otra hacia `develop` para propagar la corrección.
- Preparación de ramas y PRs autorizada dentro del issue activo. Toda fusión requiere aprobación explícita del usuario. No habilitar auto-merge.
- No hacer force push, rebase de ramas compartidas, ni eliminar ramas. Si la interfaz ofrece eliminar la rama tras fusionar, desactivar esa opción.
- Usar Git y GitHub CLI estándar; no se necesita instalar una extensión Gitflow ni añadir servicios o pipelines.
- Antes de una PR: revisar diff, pruebas relevantes, identidad Git y ausencia de secretos. Registrar resultados y bloqueos reales.
