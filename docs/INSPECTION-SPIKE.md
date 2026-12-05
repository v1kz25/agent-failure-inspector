# Evaluación de una vista de inspección local

**Decisión del issue #16.** Mantener los informes de terminal, Markdown y JSON para `v0.2.0`. La revisión manual de la primera versión preliminar localizó la diferencia a partir del informe de terminal. El ejemplo siguiente comprueba que las estadísticas mantienen la ubicación y el fallo visibles en la misma salida. La evaluación cubre un par pequeño y sintético. [Revisión manual de la primera versión preliminar](https://github.com/v1kz25/agent-failure-inspector/pull/33).

## Ejemplo evaluado

Compila el binario según las [instrucciones del README](../README.md#cli-local) y ejecuta el ejemplo desde la raíz del repositorio.

```powershell
.\bin\agent-failure-inspector.exe compare --format markdown --left-version 0.172.0 --right-version 0.172.0 .\spikes\issue-1\fixtures\codex-ok.jsonl.fixture .\spikes\issue-1\fixtures\codex-retry.jsonl.fixture
$LASTEXITCODE
```

Vista condensada del informe obtenido con Go `1.27.4` en Windows 11. El resultado fue `divergent` con código `1`. Las dos posiciones apuntan a la línea 4. La causa permanece indeterminada.

| Señal | Ejecución 1 | Ejecución 2 |
| --- | --- | --- |
| Línea de la divergencia | 4 | 4 |
| Errores observados | 0 | 1 |
| Código de salida del error observado | — | 7 |
| Posibles reintentos de herramienta | 0 | 1 |
| Intervalo observado | Desconocido | Desconocido |

El informe real añade fuente y versión, distingue avisos de API y señala que la segunda captura es limitada. Los números permiten comprobar qué cambió y dónde. La lectura del fixture se hace localmente. El informe excluye rutas, nombres de herramientas y texto de entrada.

## Qué aportaría HTML estático

HTML podría mantener juntas las referencias de las dos ejecuciones en informes anchos y enlazar internamente un resumen con sus grupos de errores. El ejemplo pequeño ya responde a las preguntas de revisión con el Markdown existente. Falta evidencia de que la navegación por tablas largas dificulte la inspección lo suficiente para mantener otra salida.

| Opción | Coste y mantenimiento |
| --- | --- |
| Terminal, Markdown y JSON | 0 € obligatorios. Comparten la proyección segura y las pruebas actuales. El JSON permite procesar resultados con herramientas locales. |
| HTML estático | 0 € obligatorios con la biblioteca estándar. Añade una plantilla, pruebas de escape y revisión en navegadores Windows. Mantiene el procesamiento offline si todos los recursos están dentro del archivo. |

Si la revisión de pares largos justifica HTML, el primer prototipo usaría la misma proyección que Markdown y JSON, sin servidor, JavaScript ni recursos remotos. Se comprobarían la ausencia de solicitudes de red y la exclusión de texto fuente, rutas y canarios. SQLite y TypeScript quedan aplazados hasta que exista una necesidad concreta.
