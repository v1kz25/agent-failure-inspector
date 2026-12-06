# Verificación de privacidad y límites

El [issue #19](https://github.com/v1kz25/agent-failure-inspector/issues/19) revisa el punto de entrada de la CLI, la lectura de trazas y su informe. Las pruebas usan archivos y marcadores sintéticos locales. Los controles de salida inspeccionan stdout y stderr.

| Superficie | Verificación reproducible |
| --- | --- |
| Entrada inexistente o cabecera desconocida | El proceso devuelve 4 y deja stdout vacío. El diagnóstico omite la ruta y los datos de entrada. |
| Más de 1 MiB o 10 000 líneas físicas | El lector aborta. El proceso devuelve 4, sin informe parcial ni canario en stderr. |
| Línea de más de 64 KiB, profundidad superior a 32, claves repetidas o último registro truncado | Las filas quedan como huecos de evidencia. Los informes JSON y Markdown devuelven 3 y omiten el contenido rechazado. |
| Destino de salida | La escritura fallida o corta devuelve 4 y muestra un diagnóstico fijo. Un destino inexistente en una redirección del shell falla al abrirse en el shell. |
| HTML y texto no confiable | La opción HTML devuelve 2. La proyección Markdown omite texto libre, enlaces y etiquetas provenientes de las entradas. |
| Originales y memoria | El proceso comprueba que las entradas queden intactas. `RawAt` copia los registros válidos previamente elegidos. Las filas rechazadas carecen de copia y los metadatos serializados omiten los bytes originales. |
| Rutas en Windows | Se comprueban sintaxis remota, dispositivos y flujos alternativos antes de abrir. Las pruebas de ruta usan puntos de unión y, si Windows permite crearlos, enlaces simbólicos en carpetas temporales. |
| Red y cuentas | La suite local y el procesado de fixtures trabajan con archivos sintéticos, la biblioteca estándar y Go con descarga de módulos y telemetría desactivadas. El análisis incluye el código local de apertura, lectura y salida. |

`go test -count=1 -timeout=2m ./...` ejecuta la matriz junto a los golden tests y canarios anteriores. La CI agrega un fuzzing acotado y prueba el ejecutable extraído del ZIP. El canario representa una categoría de datos comunes. Un resultado sin canarios no demuestra que todos los datos sensibles desaparezcan.

La proyección reduce el contenido expuesto antes de formar JSON o Markdown. Las versiones, los conteos, los códigos de salida, las posiciones y los tiempos relativos aún pueden revelar información operativa. Revisa el informe antes de compartirlo. El proceso de Go puede conservar datos temporalmente en memoria. Guarda los originales y controla quién puede acceder a la carpeta y a los informes.

El alcance comprobado es Windows con los formatos de la [matriz de compatibilidad](FORMAT-COMPATIBILITY.md). La revisión no cubre propiedades del sistema operativo, la seguridad de visores externos ni recursos de terceros.

El 6 de diciembre de 2026, la prueba local del punto de unión pasó. Windows no permitió crear los enlaces simbólicos en ese entorno y esa prueba se omitió.
