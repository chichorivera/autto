# 0003 · Sitio renderizado en servidor, panel como SPA

- **Estado:** aceptada
- **Fecha:** 2026-11

## Contexto

El sitio público vive de Google y de visitas desde el celular con datos móviles: necesita HTML completo en la primera respuesta, poco JavaScript y URLs indexables. El panel, en cambio, lo usan pocas personas con sesión iniciada, y necesita interacción rica: ordenar fotos arrastrando, validación en vivo y subida en paralelo.

## Decisión

- **Sitio:** `html/template` de Go con themes en capas, Tailwind v4 compilado y Alpine.js solo donde hace falta (galería, filtros móviles, compartir).
- **Panel:** React 19 + Vite + TypeScript estricto, compilado y embebido en el binario, consumiendo una API JSON en `/api/admin`.

## Consecuencias

- Hay dos stacks de frontend, pero con responsabilidades separadas y sin compartir código.
- Escribir un theme solo requiere HTML y CSS; no hace falta saber React.
- La API del panel queda lista para otros clientes (app móvil, integraciones) cuando se estabilice en v1.0.
- Node se usa solo en desarrollo y CI, nunca en producción.
