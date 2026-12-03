# Registro de decisiones (ADR)

Cada decisión de arquitectura relevante queda en un archivo corto: contexto, decisión y consecuencias. Las decisiones no se editan; si cambian, se escribe un ADR nuevo que reemplaza al anterior.

| # | Decisión | Estado |
|---|---|---|
| [0001](0001-paquete-web.md) | Paquete `internal/web` en lugar de `internal/http` | Aceptada |
| [0002](0002-sqlite-binario-unico.md) | SQLite embebido y un solo binario | Aceptada |
| [0003](0003-ssr-themes-spa-admin.md) | Sitio renderizado en servidor, panel como SPA | Aceptada |
| [0004](0004-csrf-y-ip-cliente.md) | CSRF con `CrossOriginProtection` y sin confiar en `X-Forwarded-For` | Aceptada |
| [0005](0005-direccion-visual-vitrina.md) | Dirección visual del theme Vitrina | Aceptada |
| [0006](0006-fotos-webp.md) | Fotos como variantes WebP sin agrandar | Aceptada |
| [0007](0007-demo.md) | Demo con datos generados y fotos compartidas | Aceptada |

Plantilla: copia el último archivo y cambia número, título y contenido.
