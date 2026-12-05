# Roadmap — agent-failure-inspector

La primera versión preliminar, `v0.1.0-rc.1`, contiene la CLI experimental de Windows validada con fixtures sintéticos. El plan para las siguientes versiones depende de las pruebas y del feedback.

1. **Validación técnica / PoC**: validar el hueco real y dependencias
2. **Configuración inicial**: crear base mínima verificable
3. **MVP incremental**: funcionalidad por issues pequeños
4. **Pruebas y estabilización**: pruebas, documentación y límites
5. **Primera versión pública**: release revisada y reproducible
6. **Ampliaciones**: funciones adicionales tras feedback

## Primeras tareas

- [Validar los formatos de trazas de Codex y Claude Code y su seguridad](TRACE-FORMATS-SPIKE.md)
- Definir modelo mínimo de fallos y algoritmo de divergencia
- Inicializar núcleo Go offline y tests
- Crear adaptadores versionados y comparación read-only

El [spike de inspección local](INSPECTION-SPIKE.md) conserva los informes Markdown y JSON como interfaz de inspección de `v0.2.0`.

## Principio de alcance

No desarrollar simultáneamente los cuatro repositorios; comenzar por openapi-contract-lab y abrir los demás sólo cuando se decida.

## Etiquetas de fase

1. Validación: `phase:validation`.
2. Preparación: `phase:setup`.
3. MVP: `phase:mvp`.
4. Estabilización: `phase:quality`.
5. Versión pública: `phase:release`.
6. Mejoras posteriores: `phase:future`.
