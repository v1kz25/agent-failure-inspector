# Contrato de la CLI y del informe JSON

Este contrato se aplica a la CLI de Windows 11 x64 y al informe con `schemaVersion: 1`. El número del esquema identifica la forma y el significado del informe. La versión de la CLI identifica el ejecutable y cada versión de productor identifica una entrada compatible. [Matriz de formatos](FORMAT-COMPATIBILITY.md).

## Comandos

| Comando | Entrada | Salida |
| --- | --- | --- |
| `help`, `-h`, `--help` | Ninguna | Ayuda en stdout, código 0. |
| `version`, `--version` | Ninguna | Nombre y versión del ejecutable en stdout, código 0. Las compilaciones de desarrollo muestran `dev`. |
| `check-fixture` | JSONL en stdin | Conteo de objetos y código 0, o diagnóstico y código 1. Comprueba el encuadre y la sintaxis de objetos. |
| `compare [--format json\|markdown] [--left-version V] [--right-version V] IZQUIERDA DERECHA` | Dos archivos locales regulares. Las opciones preceden a las rutas. | Informe UTF-8 en stdout. El formato predeterminado es JSON. |

`compare --help` muestra ayuda con código 0. Los argumentos inválidos devuelven 2 y muestran el uso en stderr. Se puede usar `--` antes de las rutas si alguna empieza por guion. Codex exige la versión exacta declarada en el lado correspondiente. Claude Code la toma de la cabecera y una declaración explícita debe coincidir con ella.

| Código de `compare` | Resultado |
| --- | --- |
| 0 | Informe `equivalent`. Las señales alineadas concuerdan y se observó el fin de turno. |
| 1 | Informe `divergent`. Difieren los estados o códigos de dos resultados alineados. |
| 2 | Argumentos o formato de salida inválidos. |
| 3 | Informe `indeterminate`. La evidencia no basta para decidir. |
| 4 | Error operativo al abrir o leer una entrada, admitir su formato o escribir el informe. |

Con códigos 0, 1 y 3 se escribe un documento completo y stderr queda vacío. Un fallo de lectura o admisión deja stdout vacío. Si falla el destino de stdout durante la escritura, puede haber recibido un prefijo. Comprueba el código de salida antes de procesarlo. Los diagnósticos y el Markdown están pensados para lectura humana. Usa JSON para automatizar.

## Campos de `schemaVersion: 1`

Los conteos son enteros no negativos. Las referencias usan líneas físicas desde 1 y, cuando hay un bloque de Claude Code, un índice desde 1. Los objetos con referencias opcionales omiten los campos desconocidos.

| Campo | Tipo y significado |
| --- | --- |
| `schemaVersion` | Entero `1`. |
| `runs` | Dos objetos, primero izquierda y luego derecha. Cada uno tiene `format`, `version` y `statistics`. |
| `runs[].format`, `runs[].version` | Cadenas controladas. Los formatos actuales son `codex-exec` y `claude-stream`. Las versiones verificadas están en la matriz. |
| `runs[].statistics.observedErrors` | Cantidad de eventos de error observados. Distintos eventos pueden pertenecer al mismo incidente. |
| `runs[].statistics.apiRetriesWithHttpStatus` | Cantidad de avisos de API con un estado HTTP conocido. |
| `runs[].statistics.apiHttpTimeouts` | Cuenta de avisos HTTP 408 o 504. `null` cuando falta código HTTP en todos los avisos o no hay avisos. |
| `runs[].statistics.observedSpanMillis` | Milisegundos entre marcas suficientes de la captura. `null` si falta evidencia. |
| `runs[].statistics.limitedCapture` | Booleano que indica limitaciones observadas. `false` señala que no se detectaron en el subconjunto leído. |
| `comparison.status`, `comparison.reason` | Estado y código descriptivo, ambos cadenas controladas. |
| `comparison.left`, `comparison.right` | Referencias opcionales al punto de evidencia de cada lado. Cada referencia tiene `line` y puede incluir `block`. |
| `comparison.matchedResults` | Cantidad de resultados concordantes en el prefijo alineado. |
| `comparison.leftRetries`, `comparison.rightRetries` | Objetos con los conteos `possibleTool` y `api` de cada ejecución. El primero es una inferencia conservadora. El segundo cuenta avisos registrados. |
| `comparison.timestampPairs`, `comparison.clockUncertain` | Cantidad de pares de marcas observadas en la comparación y booleano que indica una irregularidad detectada. |
| `comparison.firstOffset` | Objeto opcional con `millis` entero con signo y, cuando se conocen, las referencias `left` y `right`. Dado un origen observado por lado, indica el primer tiempo relativo derecho menos el izquierdo. |
| `failures` | Lista de grupos por orden de primera aparición. Puede estar vacía. |
| `failures[].category` | Código de grupo. Los actuales son `command-exit`, `tool-error`, `turn-error`, `stream-error` y `unclassified-error`. |
| `failures[].occurrences` | Lista de observaciones. Cada una tiene `run` (1 o 2), `ref` y, cuando consta, `exitCode` (entero de 32 bits con signo). |

`same-observed-results` identifica una coincidencia. `different-outcome` y `different-exit-code` describen divergencias observables. Los motivos de incertidumbre incluyen `incompatible-source`, `insufficient-evidence`, `unaligned-events`, `unaligned-operations`, `unmatched-result`, `unfinished-call`, `outcome-unavailable`, `exit-code-unavailable`, `stream-ended`, `different-lengths` e `incomplete-prefix`. El estado y las posiciones describen lo que pudo observarse. La causa permanece indeterminada.

Para un campo numérico con `null` o ausente, conserva la falta de evidencia. Cero representa una observación cuantificada. Si las dos trazas son admitidas pero difieren en fuente o versión, se informa `indeterminate`. Una versión de productor fuera de la lista devuelve 4.

## Compatibilidad y migración

En un mismo esquema se mantienen los nombres, tipos y significados de los campos documentados y los códigos de salida. Los consumidores deben aceptar campos opcionales nuevos, ignorar el orden de las propiedades y tratar motivos o categorías nuevos como códigos desconocidos sin deducir causas. Un cambio incompatible requiere un nuevo número de esquema, una explicación de migración y pruebas de la salida anterior. Para un `schemaVersion` desconocido, detén la importación automatizada y verifica qué versión de la CLI produjo el documento.

Los tres JSON de referencia se obtuvieron ejecutando `v0.2.0-rc.1` con fixtures sintéticos. Las pruebas del proceso verifican que la CLI mantiene esos campos, sus valores y los códigos para coincidencia, divergencia e incertidumbre. Se comparan valores JSON, independientemente de espacios u orden de propiedades.

## Límites y privacidad

El lector admite hasta 1 MiB, 10 000 líneas físicas y 64 KiB por línea sin su terminador. La profundidad máxima del lector de trazas es 32. Los archivos se abren en modo de lectura. El formato cubre los streams y versiones documentados en la matriz.

La exportación proyecta campos permitidos. Omite texto libre, rutas, IDs, argumentos, nombres de herramientas, resultados en bruto, marcas absolutas y huellas internas. Los conteos, versiones, tiempos relativos y posiciones pueden seguir revelando patrones operativos. Revisa el informe antes de compartirlo y guarda los originales en local.
