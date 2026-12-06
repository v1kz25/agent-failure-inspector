# Paquete local para Windows

El paquete `1.0.0` contiene un ejecutable portátil para Windows 11 x64. Para la prueba solo necesitas PowerShell y los ejemplos incluidos. El paquete contiene la licencia MIT del proyecto en `LICENSE`, además de la licencia y el aviso de patentes del SDK Go, cuya biblioteca estándar está incorporada en el ejecutable.

## Probar el paquete

Compara la suma SHA-256 del ZIP con el archivo `.zip.sha256` que lo acompaña. Extrae el ZIP en una carpeta local y abre PowerShell dentro de la carpeta que contiene el ejecutable. Ejecuta lo siguiente con los datos sintéticos incluidos.

```powershell
.\agent-failure-inspector.exe version
.\agent-failure-inspector.exe compare --format markdown --left-version 0.172.0 --right-version 0.172.0 .\fixtures\codex-ok.jsonl.fixture .\fixtures\codex-retry.jsonl.fixture
$LASTEXITCODE
```

La primera línea muestra `agent-failure-inspector 1.0.0`. El informe Markdown identifica una divergencia en la línea 4 y el código de salida es `1`. La segunda captura muestra el código 7 de la herramienta y un intervalo desconocido porque faltan marcas suficientes. La causa permanece indeterminada.

Como parte de la revisión de privacidad, comprueba que el informe muestra las posiciones, estados y códigos esperados. Los fixtures contienen marcadores ficticios como `fixture.codex.invalid`. Ese marcador, las rutas y el texto de la herramienta deben quedar fuera del informe.

Como ejemplo de evidencia insuficiente, compara `fixtures/claude-retry.jsonl.fixture` consigo mismo. La captura incluye registros desconocidos y malformados. El informe indica `indeterminate` y devuelve el código `3` aunque los dos archivos sean idénticos.

Para validar que los archivos extraídos coinciden con el manifiesto, ejecuta el siguiente bloque en la misma carpeta.

```powershell
Get-Content -LiteralPath .\SHA256SUMS.txt | ForEach-Object {
    $expected, $file = $_ -split '  ', 2
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ine $expected) {
        throw "SHA-256 distinto para $file"
    }
}
```

Las sumas detectan cambios de contenido. La procedencia se comprueba por separado.

El informe identifica la versión de productor que pudo leer. Si cambia el productor y la CLI devuelve 4 por versión no admitida, comprueba los formatos en la documentación de la entrega. Para repetir el análisis usa una captura ya disponible de una versión admitida y conserva declarada su versión original.

## Entradas, privacidad y límites

Las entradas admitidas son `codex exec --json` de `0.172.0` y `0.174.0-alpha.17`, declaradas por el usuario, y el stream `claude -p --output-format stream-json --verbose` de `2.1.332`, identificada por la cabecera. La evidencia combina fuentes públicas y fixtures sintéticos. Para Codex `0.174.0-alpha.17` también se verificaron cuatro capturas controladas de comandos y mensajes de texto. La CLI abre los archivos indicados en local y los trata como datos.

Los límites son 1 MiB por entrada, 10 000 líneas físicas, 64 KiB por línea y profundidad JSON 32. Una cabecera o versión desconocida detiene la lectura. Los huecos, datos contradictorios y comparaciones entre familias dejan el diagnóstico indeterminado. El informe omite rutas, prompts, argumentos, resultados de texto libre e IDs. Los estados, códigos, conteos y posiciones todavía pueden revelar aspectos de la ejecución. Revisa cualquier informe antes de compartirlo.

| Código | Resultado de `compare` |
| --- | --- |
| `0` | Coincidencia de señales observadas. |
| `1` | Divergencia observable. |
| `2` | Argumentos o formato de salida inválidos. |
| `3` | Comparación indeterminada. |
| `4` | Fallo al abrir, leer o escribir. |
