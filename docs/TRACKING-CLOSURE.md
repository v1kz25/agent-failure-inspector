# Cierre del seguimiento histórico — 08/12/2026

Revisión de los criterios de #1–#4 y #6–#11 sobre develop `d1508e801cd02d1590eb574832ebafee5ebad005`, después de publicar v1.0.0. No añade funcionalidades ni amplía la matriz de formatos.

| Issue | PR fusionada | Evidencia contrastada |
| --- | --- | --- |
| #1 | #22 | TRACE-FORMATS-SPIKE, fixtures públicos sintéticos, parsing, unknown y privacidad |
| #2 | #23 | Modelo del spike issue-2; equivalencia/divergencia estable y límites de causalidad |
| #3 | #24 | go.mod sin módulos externos; núcleo offline y validación de fixtures |
| #4 | #25 | internal/trace: goldens, versiones, unknown, límites/cancelación y raw solo interno |
| #6 | #26 | internal/normalize: faltantes, duplicados, desorden y evidencia contradictoria |
| #7 | #27 | internal/compare: primer punto observable, alineación ambigua y retries |
| #8 | #28 | internal/failure: evidencia exacta, separación de firmas y fallback individual |
| #9 | #29 | internal/report y pruebas CLI de privacidad: canarios y payloads Markdown excluidos; errores fijos sin datos fuente |
| #10 | #30 | Pruebas de proceso/contrato CLI, códigos de salida, originales intactos y ejecución local |
| #11 | #31 | Workflow Windows público estándar, test/vet, fuzz acotado y smoke de paquete |

## Verificación ejecutada

- Node: los dos spikes, 21 pruebas correctas, ninguna fallida u omitida.
- Go 1.27.4: `go test -count=1 -timeout=2m ./...` y `go vet ./...`, correctos.
- `FuzzTraceToReport`: 5 segundos solicitados, dos workers, timeout 90 s y GOMEMLIMIT 256 MiB; tres semillas y diez ejecuciones, correcto. Es una comprobación breve; GOMEMLIMIT es un objetivo del runtime, no un aislamiento ni límite duro de memoria.
- Dos compilaciones del ZIP Windows con el script existente: SHA-256 idéntico `030d4a8bcec3f5c54139aebde316cb268b821454df08dc55c5d5745fe2bef927`.
- ZIP extraído: SHA256SUMS de sus archivos correctos, versión 1.0.0, ejemplo Codex divergente (código 1) y Claude indeterminado (código 3).

Las pruebas CLI fallaron inicialmente dentro del sandbox del agente por las restricciones de rutas Windows; la suite completa pasó al ejecutarla fuera de ese sandbox. No se modificó código para eludir la validación de rutas. Esto no es una nueva validación en VM ni demuestra compatibilidad con productores no incluidos en FORMAT-COMPATIBILITY.

El objetivo de exportación segura se satisface mediante una lista cerrada de campos, no mediante promesas de detectar cualquier secreto. No se utilizaron trazas privadas. Los criterios se contrastan con el comportamiento actual y sus límites documentados, no solo con la existencia de PRs fusionadas.
