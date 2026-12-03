# 0002 · SQLite embebido y un solo binario

- **Estado:** aceptada
- **Fecha:** 2026-11

## Contexto

Las automotoras pequeñas no tienen equipo técnico. Cada pieza extra (Postgres, Redis, Nginx, Node en producción) es algo que se cae, se actualiza o se configura mal. Una automotora tiene de decenas a pocos miles de autos y un tráfico que SQLite maneja con holgura.

## Decisión

- La base es **SQLite** con el driver `modernc.org/sqlite` (Go puro, sin CGO), en modo WAL, `busy_timeout` de 5 s y transacciones `IMMEDIATE`.
- Las migraciones (`goose`), el theme oficial y el panel compilado se embeben con `go:embed`.
- HTTPS lo resuelve el mismo binario con `certmagic`.
- Todo el estado vive en un directorio de datos.

## Consecuencias

- Instalar es copiar un archivo; respaldar es copiar un directorio; compilar para cualquier plataforma no requiere toolchain de C.
- Una sola instancia por sitio: no hay escalado horizontal. Es aceptable para el caso de uso y se revisará si aparece un modo multi-sitio (SaaS).
- `modernc` es algo más lento que el driver con CGO; no es relevante a esta escala.
- La interfaz `media.Storage` deja abierta la opción de guardar fotos en S3 sin cambiar el resto.
