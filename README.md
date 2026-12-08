# agent-failure-inspector

> **v1.0.0 estable publicada**: CLI local para Windows 11 x64. La [matriz de formatos](docs/FORMAT-COMPATIBILITY.md) recoge los casos verificados.

Analizador local y privado de fallos en ejecuciones de agentes de programación.

## Objetivo

Comparar ejecuciones de agentes, agrupar errores y localizar el punto de divergencia con trazas procesadas localmente.

## Arquitectura actual

Go con biblioteca estándar, sin módulos externos ni base de datos. El módulo declara Go 1.27.0 y la compilación Windows se verifica con Go 1.27.4. SQLite y TypeScript fueron opciones iniciales pospuestas; no forman parte de v1.0.0. JSON y Markdown son la interfaz de inspección local.

## CLI local

Desde la raíz, con Go 1.27.4 disponible en Windows:

```powershell
go build -trimpath -o bin/agent-failure-inspector.exe ./cmd/agent-failure-inspector
.\bin\agent-failure-inspector.exe compare --left-version 0.172.0 --right-version 0.172.0 spikes/issue-1/fixtures/codex-ok.jsonl.fixture spikes/issue-1/fixtures/codex-retry.jsonl.fixture
```

El ejemplo escribe un informe JSON y devuelve `1` porque se observa una divergencia. Los informes pueden generarse en Markdown con `--format markdown`. El [contrato de la CLI](docs/CLI-CONTRACT.md) describe los comandos, los códigos de salida y el esquema JSON.

El ZIP portátil para Windows 11 x64 y su suma SHA-256 se distribuyen en las [versiones de GitHub](https://github.com/v1kz25/agent-failure-inspector/releases). La [guía del paquete para Windows](docs/WINDOWS-PREVIEW.md) explica cómo comprobarlo y probarlo con ejemplos sintéticos. El [procedimiento local de compilación](docs/DEVELOPMENT.md#candidato-local-para-windows) genera el mismo tipo de paquete.

## Alcance de v1.0.0

- leer el subconjunto verificado de streams JSONL públicos de Codex CLI 0.172.0 y 0.174.0-alpha.17 y Claude Code 2.1.332; no importar indiscriminadamente rollouts internos o transcripts
- conservar eventos y errores con incertidumbre explícita; bytes fuente solo en memoria interna, excluidos de los informes
- comparar dos ejecuciones y localizar divergencias
- exportar informes JSON v1 y Markdown con lista cerrada de campos, sin texto libre, rutas o identificadores fuente; revisar metadatos antes de compartir

### Fuera del MVP

- visor universal de todos los agentes
- interceptar TLS
- cloud y telemetría
- LLM/API comerciales
- replay que ejecute acciones

## Desarrollo

- Ver [roadmap](docs/ROADMAP.md), [guía de desarrollo](docs/DEVELOPMENT.md) y [AGENTS.md](AGENTS.md).
- El punto de entrada son los GitHub Issues, no implementar el MVP de golpe.
- Desarrollo principalmente desde Windows 11; sin infraestructura de pago.

## Riesgos

Formatos internos inestables, alta sensibilidad de logs, falsos diagnósticos y mantenimiento de adaptadores.

## Referencias

- https://github.com/camtrik/agent-trail
- https://github.com/Atituiset/agent-viewer
- https://github.com/openai/codex/blob/main/codex-rs/rollout-trace/README.md

## Licencia

El proyecto se distribuye bajo la [licencia MIT](LICENSE). El paquete de Windows incluye además la licencia y el aviso de patentes de Go.
