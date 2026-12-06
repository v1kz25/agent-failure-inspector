# agent-failure-inspector

> Estado: CLI local experimental, verificada con fixtures sintéticos y capturas controladas de Codex. Consulta la [matriz de formatos](docs/FORMAT-COMPATIBILITY.md).

Analizador local y privado de fallos en ejecuciones de agentes de programación.

## Objetivo

Comparar ejecuciones de agentes, agrupar errores y localizar el punto de divergencia con trazas procesadas localmente.

## Stack provisional

Go + SQLite + TypeScript (interfaz web local sólo si el spike lo valida). La versión concreta y la idoneidad se validarán en el primer spike técnico.

## CLI local

Desde la raíz, con Go 1.27 disponible en Windows:

```powershell
go build -trimpath -o bin/agent-failure-inspector.exe ./cmd/agent-failure-inspector
.\bin\agent-failure-inspector.exe compare --left-version 0.172.0 --right-version 0.172.0 spikes/issue-1/fixtures/codex-ok.jsonl.fixture spikes/issue-1/fixtures/codex-retry.jsonl.fixture
```

El ejemplo escribe un informe JSON y devuelve `1` porque se observa una divergencia. Los informes pueden generarse en Markdown con `--format markdown`. El [contrato de la CLI](docs/CLI-CONTRACT.md) describe los comandos, los códigos de salida y el esquema JSON.

El ZIP portátil para Windows 11 x64 y su suma SHA-256 se distribuyen en las [versiones de GitHub](https://github.com/v1kz25/agent-failure-inspector/releases). La [guía de la vista previa para Windows](docs/WINDOWS-PREVIEW.md) explica cómo comprobarlo y probarlo con ejemplos sintéticos. El [procedimiento local de compilación](docs/DEVELOPMENT.md#candidato-local-para-windows) genera el mismo tipo de paquete.

## Alcance del MVP

- importar traces locales de Codex y Claude Code con formatos verificados
- normalizar eventos esenciales y errores sin perder fuente raw
- comparar dos ejecuciones y localizar divergencias
- exportar diagnósticos locales con redacción de secretos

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
