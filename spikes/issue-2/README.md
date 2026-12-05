# Modelo mínimo de divergencia

Este [spike del issue #2](https://github.com/v1kz25/agent-failure-inspector/issues/2) parte de los dos streams públicos evaluados en el [issue #1](../../docs/TRACE-FORMATS-SPIKE.md). Prueba un modelo en memoria con observaciones sintéticas ya preparadas. La adaptación de archivos, la normalización de producción y la comparación integrada pertenecen a los issues #4, #6 y #7, respectivamente.

## Evidencia mínima

| Registro | Campos y significado |
| --- | --- |
| Ejecución | Familia de la fuente, versión declarada o de procedencia conocida (o `null`), lista ordenada de observaciones y `complete`, que indica cierre del alcance capturado. Un cierre de alcance no acredita éxito ni cobertura de todo el agente. |
| Llamada | ID local, herramienta, clave de operación comparable y referencia de línea (más índice de bloque basado en uno si procede). La clave de operación representa la intención acordada para el par de capturas. En el spike se asigna a mano. Los nombres de herramienta o las coincidencias textuales aisladas son evidencia insuficiente para construirla. |
| Resultado | ID local de la llamada, `ok`, `error` o `unknown` y código de salida entero si es verificable. `null` expresa ausencia o inaplicabilidad. Un fallo observado puede ser del proceso, de la herramienta o de su entorno. |
| Hueco | Registro desconocido, ilegible o incompleto que podría ocultar una llamada o resultado. La línea identifica el punto afectado. Un evento conocido e irrelevante para el alcance puede omitirse al preparar las observaciones, siempre que se pueda justificar. |

Cada observación admite timestamp declarado o `null`. El orden de fuente gobierna la comparación. Los relojes, la duración y los IDs de sesión no se usan para emparejar capturas. El modelo representa un solo carril secuencial por captura. Si hay subagentes o flujos paralelos cuya relación se desconoce, se representa un hueco. Los IDs solo enlazan llamadas y resultados dentro de su captura. Para Codex, `item.id` y `exit_code` pueden aportar ese enlace y código. En Claude, `tool_use_id` enlaza el resultado y `is_error` aporta una señal de herramienta. El texto `Exit code N` sigue siendo texto y la omisión de `is_error` solo permite `ok` cuando la fuente y el contexto lo sostienen. [Matriz de formatos del issue #1](../../docs/TRACE-FORMATS-SPIKE.md#matriz-de-fuentes).

`possibleRetryOf` apunta a la llamada previa cuando la siguiente llamada repite exactamente herramienta y operación después de un resultado de error. Expresa una posibilidad basada en las observaciones. Una llamada repetida puede ser deliberada, y un reintento de API representa una señal distinta.

## Regla de comparación

Recorrer el prefijo observado en orden de fuente. Alinear dos llamadas solo si coinciden herramienta y operación, y aceptar cada resultado únicamente si su ID corresponde a la llamada pendiente en su captura. Entre resultados alineados, la primera diferencia de estado o de códigos verificables es la primera divergencia observable. Los dos códigos deben ser aplicables a la operación comparada. Con el mismo estado y un código disponible solo de un lado, se devuelve `indeterminate`. Dos códigos ausentes permiten comparar el estado sin afirmar nada sobre la salida del proceso.

Un hueco anterior, llamada solapada, ID duplicado, resultado huérfano o ausente, estado desconocido, captura parcial o llamadas que dejan de alinearse impiden certificar una divergencia posterior. Una divergencia ya observada en el prefijo conserva su condición aunque el resto de la captura sea parcial. Las secuencias de distinta longitud quedan indeterminadas porque puede cambiar la cobertura. La equivalencia exige al menos un resultado comparable y el fin declarado de ambos alcances.

Los resultados públicos del experimento contienen estado, motivo, referencias a las líneas afectadas y cantidad de resultados coincidentes en el prefijo. `equivalent` significa coincidencia en las señales observadas. `divergent` señala una diferencia concreta entre resultados alineados. `indeterminate` señala evidencia insuficiente para localizarla. El primer resultado distinto no demuestra causalidad. El algoritmo recorre ambas listas una vez, conserva los IDs vistos y puede detenerse al hallar la primera diferencia o hueco.

## Pruebas ejecutadas

En Windows 11 con Node.js `26.13.1`, desde la raíz:

```powershell
node --check spikes/issue-2/divergence.mjs
node --test spikes/issue-1/trace-poc.test.mjs spikes/issue-2/divergence.test.mjs
```

Pasaron **21 pruebas**: 13 del spike de formatos y 8 del modelo. Los golden tests usan dos ejecuciones equivalentes y otras dos divergentes. Comprueban el resultado exacto y estable de cada comparación. La suite cubre además posibles reintentos, incertidumbre anterior a una diferencia, registros faltantes, solapamiento, IDs duplicados, resultados huérfanos y códigos asimétricos. Las cuatro ejecuciones son sintéticas y los números de línea son referencias del modelo. La validez del emparejamiento con capturas independientes sigue pendiente.
