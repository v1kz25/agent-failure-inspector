# Regresión de formatos de v0.2.0-rc.1

Datos consultados el 5 de diciembre de 2026. La matriz describe la reacción de la CLI frente a entradas sintéticas y la evidencia pública consultada. El [spike de formatos](TRACE-FORMATS-SPIKE.md) distingue los streams públicos de los rollouts y transcripts internos.

| Productor y versión | Evidencia | Resultado de la regresión |
| --- | --- | --- |
| Codex CLI `0.172.0` | Tipos y emisor públicos en `3d86e43b075adeba2193ec5c22ac92f55afd82e6`, ejercitados con fixtures sintéticos. [Tipos del stream](https://github.com/openai/codex/blob/3d86e43b075adeba2193ec5c22ac92f55afd82e6/codex-rs/exec/src/exec_events.rs). | Se acepta el subconjunto observado de `codex exec --json` con versión declarada. El par de prueba devuelve divergencia y código 1. |
| Claude Code `2.1.332` | Release `eb8e6d253d0dbee6e52fb0d5fdcb72c9396fe3e8` y tipos públicos del SDK contrastados con fixtures sintéticos. [Release oficial](https://github.com/anthropics/claude-code/releases/tag/v2.1.332). | Se acepta el subconjunto de `claude -p --output-format stream-json --verbose` con versión en la cabecera. La captura con huecos devuelve indeterminado y código 3. |
| Codex CLI `0.174.0` | Los tipos públicos conservan los campos de comando usados por el lector. El ciclo de emisión también puede reconciliar finales pendientes. Faltan capturas controladas del binario para fijar esa semántica. [Tipos](https://github.com/openai/codex/blob/2d42293d1d32079068f1e4ed8aa70fdbf146ec01/codex-rs/exec/src/exec_events.rs) · [Emisor](https://github.com/openai/codex/blob/2d42293d1d32079068f1e4ed8aa70fdbf146ec01/codex-rs/exec/src/event_processor_with_jsonl_output.rs). | Una versión declarada `0.174.0` produce código 4 y stdout vacío. |
| Claude Code `2.1.334` | Release en `7b7ce75d2c64d7ec3d4119baaefa92e85bb5b38e`. Las notas públicas carecen de un contrato de captura y ejemplos suficientes para validar diferencias de orden y resultados. [Release oficial](https://github.com/anthropics/claude-code/releases/tag/v2.1.334). | Una cabecera sintética `2.1.334` produce código 4 y stdout vacío. |

El proceso también comprueba una versión preliminar de Codex sin verificar, versiones ausentes o contradictorias y que los diagnósticos de stderr omitan los datos fuente. El smoke de Windows extrae el ZIP, valida los SHA-256, comprueba la versión y ejecuta el ejemplo de cada productor. Los tests del lector conservan la evidencia de eventos incompletos y desconocidos. Una versión declarada por el llamador en Codex sigue siendo una declaración, porque su stream carece de ese identificador.

Las versiones admitidas por la versión publicada `v0.2.0-rc.1` se limitan a Codex `0.172.0` y Claude Code `2.1.332`.

## Verificación local del issue #14

Se generaron cuatro streams autorizados de `codex exec --json` en Windows el 5 de diciembre de 2026 con Codex CLI `0.174.0-alpha.17`, usando un perfil aislado y archivos de prueba ficticios. El 6 de diciembre se revisaron las capturas sin iniciar sesiones nuevas. Los archivos originales y los textos de los mensajes quedaron en local. [Release y revisión de referencia](https://github.com/openai/codex/releases/tag/rust-v0.174.0-alpha.17) · [Tipos del emisor](https://github.com/openai/codex/blob/097a2c3a077df104c771fd85e4707ed8030b0579/codex-rs/exec/src/exec_events.rs).

| Riesgo comprobado | Evidencia y resultado del binario de desarrollo |
| --- | --- |
| Perder un emparejamiento por texto intercalado | Ambas capturas tienen un mensaje de texto antes del mismo comando. Se obtuvo `divergent` en la línea 5, con código 0 frente a 1 y un posible reintento en la segunda captura. |
| Confundir comandos distintos que dieron la misma salida | Ambos comandos terminaron con código 0 y produjeron la misma salida. Se obtuvo `indeterminate` en la línea 4. |
| Perder la equivalencia por un mensaje de texto | Una captura comparada consigo misma produjo `equivalent`. El caso sintético en el que solo un lado omite un mensaje también conservó la equivalencia. |
| Tratar un registro ambiguo como narración | Fixtures sintéticos con texto malformado, un campo adicional, un evento de herramienta desconocido o un identificador reutilizado mantienen el resultado indeterminado en su primera posición afectada. |
| Admitir versiones por proximidad | La versión publicada rechazó `0.174.0-alpha.17`. El binario nuevo admite esa versión exacta y rechazó `0.174.0-alpha.18` con código 4 y stdout vacío. La versión estable `0.174.0` sigue fuera del conjunto comprobado. |

El control directo del comando que fallaba devolvió 7. El stream registró 1 para ambas llamadas. El informe conserva el código presente en el stream y la causa queda indeterminada.

En Go `1.27.4` pasaron `go test -count=1 -timeout=2m ./...`, `go vet ./...` y la comparación local de los pares con un ejecutable creado mediante `go build -trimpath`. Se comprobó que las cuatro capturas conservaron sus sumas SHA-256. Los fixtures versionados son sintéticos y comprueban que los informes omitan canarios, identificadores, argumentos y resultados libres. La evidencia cubre comandos de terminal y mensajes de texto en Codex. No se generaron capturas de Claude Code para esta tarea.
