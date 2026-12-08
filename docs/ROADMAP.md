# Roadmap — agent-failure-inspector

## Estado actual

[v1.0.0 estable](https://github.com/v1kz25/agent-failure-inspector/releases/tag/v1.0.0) publicada y sincronizada a develop mediante la PR #45. CLI local Windows 11 x64, Go con biblioteca estándar, contrato CLI/JSON v1, informes Markdown, comparación conservadora y estadísticas observadas. MIT; sin servicios ni coste adicional obligatorio.

La [matriz de formatos](FORMAT-COMPATIBILITY.md) limita el soporte a los streams probados: Codex 0.172.0 y 0.174.0-alpha.17 y Claude Code 2.1.332. No se afirma soporte universal, causalidad de fallos o anonimización absoluta.

## Fases completadas y evidencia

| Fase / issues | PRs fusionadas y documentación |
| --- | --- |
| Validación #1/#2 | PR #22 y #23; [formatos](TRACE-FORMATS-SPIKE.md) y [modelo](../spikes/issue-2/README.md) |
| Núcleo y lectores #3/#4 | PR #24 y #25; [guía técnica](DEVELOPMENT.md) |
| Normalización, comparación y firmas #6/#7/#8 | PR #26/#27/#28; incertidumbre y divergencia observable, sin inferir causa |
| Informes, CLI y seguridad #9/#10/#11 | PR #29/#30/#31; [privacidad](PRIVACY-VERIFICATION.md) y [contrato](CLI-CONTRACT.md) |
| Previews y estadísticas | PR #33 y #35–#40; [matriz](FORMAT-COMPATIBILITY.md) |
| Contrato, privacidad, reproducibilidad y v1.0.0 | PR #41–#45; [paquete Windows](WINDOWS-PREVIEW.md) |

Las evidencias de previews conservan su fecha y alcance histórico; el número de versión no amplía por sí solo las garantías del lector.

La [revisión de cierre histórico](TRACKING-CLOSURE.md) relaciona criterios, implementaciones y pruebas ejecutadas tras v1.0.0.

## Después de v1.0.0

No hay otra versión comprometida. Nuevos adaptadores requieren evidencia de la versión exacta y regresión; SQLite, interfaz TypeScript y visor universal permanecen pospuestos. El [spike de inspección](INSPECTION-SPIKE.md) conserva JSON/Markdown como interfaz. El uso real se abordará cuando el propietario lo decida.

## Trabajo y mantenimiento

Una tarea pequeña por issue y rama desde develop, PR revisable y fusión solo con aprobación. Nunca leer trazas privadas o generar sesiones de agentes por el mero mantenimiento de documentación.

Se conservan las etiquetas de fases: phase:validation, phase:setup, phase:mvp, phase:quality, phase:release, phase:future. El cierre administrativo de los issues requiere contrastar criterios con implementación, pruebas y PRs, no solo el estado de la release.
