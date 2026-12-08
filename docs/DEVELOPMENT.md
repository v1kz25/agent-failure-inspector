# Desarrollo — agent-failure-inspector

## Estado

La [v1.0.0 estable](https://github.com/v1kz25/agent-failure-inspector/releases/tag/v1.0.0) está publicada y sincronizada a develop. El contenido siguiente conserva la evolución por issues; las verificaciones antiguas no amplían la matriz actual de formatos. El [spike de formatos de trazas](TRACE-FORMATS-SPIKE.md) contiene una prueba de concepto aislada. El núcleo Go inicial del [issue #3](https://github.com/v1kz25/agent-failure-inspector/issues/3) incluye una CLI de comprobación de fixtures. El módulo usa la biblioteca estándar y declara la serie Go 1.27, verificada con Go `1.27.4` en Windows 11 26H2 x64. [Distribución oficial para Windows](https://go.dev/dl/) · [Licencia de Go](https://go.dev/LICENSE).

## Entorno actual

- Windows 11; Git, GitHub CLI (`gh`), Codex en desktop/VS Code/CLI.
- v1.0.0 publicada: CLI Go con biblioteca estándar; sin SQLite, TypeScript ni interfaz web. Go 1.27.4 verificado, con módulo de serie 1.27.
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

`check-fixture` lee los bytes suministrados por stdin y cuenta objetos JSON separados por línea. Acepta LF y CRLF, omite líneas en blanco y exige al menos un objeto. En el primer error, devuelve código `1` y un mensaje sin contenido de entrada. Los argumentos incorrectos devuelven `2`. Los límites son 1 MiB, 10 000 líneas físicas y 64 KiB por línea sin contar su terminador. La validación se limita a UTF-8 y estructura JSONL.

En la verificación del núcleo pasaron `go test -count=1 ./...`, `go vet ./...` y `go build -trimpath` del comando. El ejecutable devolvió 5 objetos para el fixture Codex y 4 para el Claude. Rechazó una entrada malformada con código `1` sin mostrar el contenido. Se usó el ZIP oficial de Go con SHA-256 verificado, cachés temporales y telemetría del SDK desactivada para la comprobación.

## Adaptadores de trazas

El [issue #4](https://github.com/v1kz25/agent-failure-inspector/issues/4) añade dos adaptadores internos que leen un `io.Reader` suministrado por el llamador. El motor comparte con `check-fixture` el encuadre JSONL y los límites físicos.

| Entrada candidata | Versión aceptada por el adaptador | Evidencia comprobada |
| --- | --- | --- |
| `codex exec --json` | `0.172.0`, declarada por el llamador porque el stream carece de ese campo | Tipos y emisor públicos fijados por el spike. Golden tests con fixtures sintéticos. |
| `codex exec --json` | `0.174.0-alpha.17`, declarada por el llamador | Cuatro capturas controladas en Windows y regresión con fixtures sintéticos. [Alcance de la verificación](FORMAT-COMPATIBILITY.md#verificación-local-del-issue-14). |
| `claude -p --output-format stream-json --verbose` | `2.1.332`, declarada en `system/init` | Formato público y comportamiento contrastado con el SDK público. Golden tests con fixtures sintéticos. |

El intento de generar una captura con Codex `0.173.0-alpha.4.1` y un simulador local agotó el tiempo de espera antes de la primera petición. La suite del repositorio se reproduce con datos sintéticos, sin leer las capturas controladas ni usar credenciales o cuota. [Fuentes y límites del spike](TRACE-FORMATS-SPIKE.md#matriz-de-fuentes).

La primera línea no vacía debe identificar el productor. Versiones desconocidas, discrepancias de versión y cabeceras mezcladas abortan la lectura. Una vez identificada la fuente, se devuelve una entrada por registro físico no vacío. Los registros desconocidos e incompletos conservan su número de línea y sus bytes en el contenedor interno. Las líneas rechazadas por UTF-8, sintaxis, claves duplicadas, profundidad superior a 32 o longitud llevan solo un código fijo. Un objeto completo al final puede carecer de LF. Un final inválido sin LF se marca como posible truncado. Los límites de archivo y de líneas abortan la lectura, y la cancelación se comprueba entre lecturas.

La vista estructurada expone tipos conocidos, estados y códigos de salida observados en Codex, además de índices y marcas de error de bloques en Claude. Si un mensaje de Claude incluye un bloque desconocido, el registro lo indica y conserva los bloques interpretados. Los campos ausentes permanecen ausentes. Los bytes sensibles se conservan en memoria y `RawAt` devuelve una copia del registro explícitamente elegido. La serialización de los metadatos omite los registros fuente y los IDs de herramientas. Los adaptadores leen únicamente su entrada y los diagnósticos operativos se limitan a mensajes fijos.

En Windows 11 con Go `1.27.4` pasaron `go test -count=1 -v ./...`, `go vet ./...` y la prueba del ejecutable compilado con `go build -trimpath`. Se comprobaron los golden tests de ambas fuentes, límites, cancelación, registros dañados y errores sin eco de la entrada. También pasaron las 21 pruebas de regresión de Node.js.

## Normalización de eventos

El [issue #6](https://github.com/v1kz25/agent-failure-inspector/issues/6) define el modelo interno `schemaVersion: 1`. Cada ejecución conserva fuente, versión declarada e ID local de sesión. Cada evento conserva su número de línea y, si viene de un bloque de Claude, su índice basado en uno. El orden es el de la captura. Una marca declarada en `assistant` de Claude se expresa en UTC cuando puede leerse como RFC 3339. Las marcas ausentes permanecen ausentes y las inválidas llevan una nota. [Tipos del SDK](https://code.claude.com/docs/en/agent-sdk/typescript.md#sdkassistantmessage).

El modelo separa llamadas, actualizaciones, resultados de herramienta, resultados de turno, errores del stream, avisos de reintento de API y huecos. Un resultado se enlaza por ID local únicamente con una llamada anterior sin ambigüedad. Los resultados sin llamada, las llamadas sin resultado, los IDs duplicados, el trabajo solapado o anidado y los encabezados de sesión adicionales quedan señalados. Un comando contradictorio o un registro con otro ID de sesión dejan un hueco. Un `is_error` ausente en Claude mantiene el resultado de herramienta en `unknown`, aunque el turno termine correctamente. Codex conserva el código numérico cuando está presente e indica `unknown` ante una contradicción entre código y estado. Un código que aparezca en texto de salida no se interpreta. [Tipos de Codex fijados por el spike](https://github.com/openai/codex/blob/3d86e43b075adeba2193ec5c22ac92f55afd82e6/codex-rs/exec/src/exec_events.rs).

Una repetición inmediata de la misma herramienta y entrada tras un error enlazado puede marcarse como `possibleRetryOf` si la secuencia es continua y sin solapamiento. La igualdad se comprueba dentro de cada captura con la entrada observada y nunca pretende identificar una operación equivalente entre herramientas. Los avisos `system/api_retry` conservan por separado intento, límite, espera y estado HTTP cuando están disponibles. El primer fallo observado no demuestra su causa. [Avisos de reintento de Claude](https://code.claude.com/docs/en/headless#handle-api-retries).

La proyección conserva la presencia de salida y la referencia a los bytes del lector. Los payloads, los nombres de herramientas y los IDs privados quedan fuera de la serialización de metadatos. Incluso los metadatos son de uso local porque pueden incluir marcas temporales sensibles. Un evento ambiguo o ilegible se mantiene como hueco en su posición original. La comparación entre ejecuciones y la redacción de exportaciones tienen sus propios issues.

En Windows 11 con Go `1.27.4` pasaron `go test -count=1 -v ./...`, `go vet ./...` y las 21 pruebas de regresión de Node.js. Los cuatro golden tests usan el corpus sintético de los adaptadores. La variante de éxito de Claude declara `is_error: false` para comprobar una señal equivalente a la de Codex. El fixture original conserva esa marca ausente y verifica `unknown`. También se probaron datos contradictorios, salida referenciada, marcas desordenadas y huecos que impiden inferir reintentos. La evidencia sigue limitada a las fuentes y fixtures del spike.

## Comparación de ejecuciones

El [issue #7](https://github.com/v1kz25/agent-failure-inspector/issues/7) compara dos ejecuciones normalizadas de la misma fuente y versión. Alinea un prefijo ordenado y empareja llamadas cuando coinciden la herramienta y la entrada exacta observada. Los resultados deben referirse a las dos llamadas ya emparejadas. Las huellas de entrada se usan solo en memoria. Si las operaciones dejan de alinearse o hay huecos, resultados ausentes, códigos asimétricos o evidencia ambigua, el resultado es `indeterminate` en la primera posición afectada.

`divergent` señala el primer estado o código distinto entre resultados que pudieron alinearse. `equivalent` exige un resultado alineado y el fin de turno observado en ambas capturas. Un error terminal del stream interrumpe el prefijo. La equivalencia se limita a las señales representadas. Se cuentan los avisos de API y los posibles reintentos de herramienta de cada captura por separado. El primer desfase de tiempo relativo se calcula a partir de pares de marcas válidas del prefijo comparable. Los relojes ausentes o desordenados limitan esa medición. El desfase y los reintentos no determinan por sí mismos una divergencia ni una causa.

El [issue #14](https://github.com/v1kz25/agent-failure-inspector/issues/14) reconoce `item.completed` de tipo `agent_message` en Codex cuando el elemento contiene únicamente `id`, `type` y `text`, con identificador válido y texto de tipo string. Se conserva la referencia y el texto queda fuera de las exportaciones. Esos mensajes se omiten al alinear resultados, aunque una narración entre el fallo y la siguiente llamada interrumpe la inferencia de reintento. Un identificador duplicado, una forma de mensaje inesperada u otro tipo de evento desconocido conserva la incertidumbre. Se sigue comparando la entrada exacta del comando. Los mensajes de razonamiento y otras clases de herramientas quedan fuera de esta ampliación. [Matriz de observaciones y regresiones](FORMAT-COMPATIBILITY.md#verificación-local-del-issue-14).

En Windows 11 con Go `1.27.4` se verificaron los fixtures de Codex y Claude, resultados repetidos, reordenamiento, registros faltantes o adicionales, errores del stream y marcas temporales desordenadas con `go test -count=1 ./...` y `go vet ./...`.

## Firmas de errores

El [issue #8](https://github.com/v1kz25/agent-failure-inspector/issues/8) agrupa errores de herramienta enlazados con la misma fuente, versión, herramienta, entrada y salida textual exactas. En Codex, además, el código de salida debe estar presente, ser distinto de cero y coincidir. En Claude, `is_error: true` acredita el error de herramienta y el texto permanece texto. Las firmas se calculan en memoria y los grupos muestran solo categoría, referencia, número de ejecución y código disponible.

Una salida vacía, estructurada o ausente, un resultado huérfano o una clasificación incierta dejan cada error en un grupo individual. Los errores de turno y stream tienen categorías distintas y también quedan individuales. Las interrupciones con estado desconocido, declinaciones y avisos de reintento quedan fuera del recuento de errores. Una firma compartida describe coincidencia de evidencia. La causa permanece indeterminada.

## Informes JSON y Markdown

El [issue #9](https://github.com/v1kz25/agent-failure-inspector/issues/9) aplica una lista cerrada de campos. El informe contiene fuentes y versiones admitidas, estados, posiciones numéricas, códigos, conteos y desfase relativo. Quedan fuera el texto libre, las rutas, los IDs, las marcas temporales absolutas, los nombres de herramientas y las huellas internas. Así se ocultan tanto los secretos simulados conocidos como el contenido libre que no coincide con ningún patrón. Los informes pueden revelar la estructura de una ejecución o señales operativas, por lo que su publicación sigue requiriendo revisar el resultado final.

La generación es local y determinista. Un formato de exportación, fuente, versión o esquema desconocidos producen un error fijo sin informe parcial. El Markdown contiene únicamente etiquetas generadas por el programa y campos numéricos o controlados. La suite comprueba que las rutas, tokens, enlaces y etiquetas HTML de los fixtures quedan fuera de ambos formatos.

El [issue #15](https://github.com/v1kz25/agent-failure-inspector/issues/15) añade `runs[].statistics` al JSON y una tabla al Markdown. `observedErrors` cuenta eventos de error observados, que pueden describir distintos momentos de un mismo incidente. Los avisos de API y posibles reintentos de herramienta siguen separados en la comparación. Cuando el stream tiene huecos, resultados desconocidos, evidencia ambigua o falta un límite de captura, `limitedCapture` indica que los conteos observados pueden omitir eventos. Su ausencia solo indica que esas limitaciones no se detectaron en el subconjunto leído.

`apiHttpTimeouts` cuenta avisos de reintento con código HTTP 408 o 504 dentro de los `apiRetriesWithHttpStatus` avisos con código conocido. Si ningún aviso trae código, el resultado es `null` en JSON y «desconocido» en Markdown. Un texto que diga que hubo un timeout, un código de proceso o un aviso de API sin código no acredita un timeout de herramienta o de conexión. [Avisos de Claude Code](https://code.claude.com/docs/en/headless#handle-api-retries) · [Semántica de HTTP 408 y 504](https://www.rfc-editor.org/rfc/rfc9110.html#section-15).

`observedSpanMillis` es el intervalo entre la primera y la última marca observada de registros distintos. Se exige un inicio de sesión, un resultado terminal conocido y marcas ordenadas sin huecos ni ambigüedad detectada. El intervalo puede ser cero y queda desconocido si falta evidencia o el reloj retrocede. Los formatos actuales carecen de marcas comprobadas para ambos límites, así que el intervalo describe solo el tramo observado. Las marcas absolutas quedan fuera del informe.

## Uso de la CLI

El [issue #10](https://github.com/v1kz25/agent-failure-inspector/issues/10) integra los lectores, el modelo y los informes. `help` muestra el uso y `version` identifica las compilaciones de desarrollo como `dev`. La [prueba del README](../README.md#cli-local) usa archivos sintéticos. Coloca las opciones antes de las dos rutas. Codex requiere `--left-version` o `--right-version` en el lado correspondiente. El lector de Claude usa la versión de su cabecera.

El [contrato público de la CLI y JSON](CLI-CONTRACT.md) fija la interpretación de los campos, los códigos de salida y la política de migración del [issue #18](https://github.com/v1kz25/agent-failure-inspector/issues/18).

`compare` escribe el informe UTF-8 en stdout. Los diagnósticos operativos se envían a stderr sin los argumentos o contenido de entrada. En Windows se aceptan archivos regulares en unidades locales y se rechazan unidades remotas, rutas UNC, dispositivos, flujos alternativos y enlaces o puntos de reanálisis de la ruta. Los archivos se abren en modo de lectura. Los límites de tamaño y profundidad son los de los adaptadores. La comparación entre familias distintas conserva la incertidumbre documentada.

| Código de `compare` | Significado |
| --- | --- |
| `0` | Coincidencia de señales observadas. |
| `1` | Divergencia observable. |
| `2` | Argumentos o formato de salida inválidos. |
| `3` | Comparación indeterminada, con informe. |
| `4` | Fallo al abrir, leer o escribir. |

En Windows 11 con Go `1.27.4` pasaron `go test -count=1 ./...`, `go vet ./...` y la prueba del ejecutable compilado. El ejemplo del README devolvió divergencia y código `1`, con el archivo intacto. Los tests del proceso cubrieron ambos formatos de informe, los cinco códigos y el rechazo de un punto de unión de Windows. La prueba que crea enlaces simbólicos se omitió por falta de ese permiso local.

## CI y pruebas de seguridad

La [verificación de privacidad y límites](PRIVACY-VERIFICATION.md) describe la cobertura de las pruebas por superficie y las limitaciones de las exportaciones.

El [issue #11](https://github.com/v1kz25/agent-failure-inspector/issues/11) configura un runner estándar `windows-2025` para el repositorio público, con las acciones MIT de checkout y Go fijadas por commit. El job verifica la visibilidad antes de solicitar el runner. Las pruebas, el análisis con `go vet` y el smoke se ejecutan sin proveedor de modelos, credenciales de agentes ni descargas del módulo. La preparación de la VM obtiene el código y el SDK. El workflow usa permisos de lectura, telemetría de Go desactivada y ningún artefacto publicado. [Coste de runners estándar en repositorios públicos](https://docs.github.com/en/actions/concepts/billing-and-usage).

El fuzzing de `FuzzTraceToReport` usa semillas sintéticas de las dos fuentes y comprueba límites, orden, inmutabilidad y salida sin canarios. En CI se limita a cinco segundos de fuzzing, dos trabajadores, un timeout de 90 segundos y un objetivo de memoria de 256 MiB para el runtime de Go. El objetivo de memoria es orientativo. Los límites de importación efectivos siguen siendo 1 MiB, 10 000 líneas, 64 KiB por línea y profundidad 32.

## Candidato local para Windows

El [issue #21](https://github.com/v1kz25/agent-failure-inspector/issues/21) usa el procedimiento de compilación reproducible para preparar `v1.0.0`. La [matriz de compatibilidad](FORMAT-COMPATIBILITY.md) recoge los casos admitidos y rechazados. Desde un checkout limpio en Windows, ejecuta el script con PowerShell 7 en un entorno que permita scripts locales y con Go `1.27.4`, la versión verificada en CI. Si usas un SDK portátil, pasa la ruta a `go.exe` con `-GoExe`. La prueba del ejecutable extraído también se puede hacer desde Windows PowerShell 5.1.

```powershell
.\scripts\build-windows-preview.ps1
```

Cada ejecución crea un directorio nuevo en `dist/`. El ZIP contiene el ejecutable Windows x64, la [guía de prueba](WINDOWS-PREVIEW.md), cuatro fixtures sintéticos, la [licencia MIT del proyecto](../LICENSE), los avisos del SDK y un manifiesto de los archivos. Compara también el SHA-256 del ZIP con su archivo contiguo. El script compila con `-trimpath`, sin metadatos Git y con `CGO_ENABLED=0`. Usa la biblioteca estándar y desactiva la descarga de módulos, la selección automática del SDK y la telemetría de Go durante la compilación. [Licencia de Go](https://go.dev/LICENSE).

El [issue #20](https://github.com/v1kz25/agent-failure-inspector/issues/20) fija los finales de línea de las entradas de compilación y del material empaquetado. El ZIP escribe las entradas en orden fijo con fecha y atributos constantes. Para comprobar reproducibilidad, usa dos checkouts nuevos del mismo commit en Windows con el mismo SDK Go y versión de PowerShell 7. Compila en ambas carpetas y compara el SHA-256 del ejecutable y del ZIP. La CI vuelve a generar el paquete, compara ambos ZIP y prueba el ejecutable de un ZIP extraído.

La revisión del candidato precede a la publicación. La compilación local y su smoke se pueden hacer sin cuentas de agentes ni capturas privadas.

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
