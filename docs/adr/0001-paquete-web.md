# 0001 · Paquete `internal/web` en lugar de `internal/http`

- **Estado:** aceptada
- **Fecha:** 2026-11

## Contexto

La especificación nombraba `internal/http`. Ese nombre choca con `net/http`, que el mismo paquete importa en todos sus archivos: obliga a usar alias (`nethttp`) o hace que el código sea ambiguo al leerlo.

## Decisión

El paquete de router, middleware y handlers se llama `internal/web`.

## Consecuencias

- Las importaciones quedan sin alias y el código se lee como Go idiomático.
- La documentación y el SPEC se refieren a `internal/web`.
