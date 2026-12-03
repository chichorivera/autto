# Changelog

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versionado [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Agregado

- **Demo:** automotora de ejemplo con modelos populares en Chile y fotos reales con licencia libre, en dos perfiles (`minimo` y `amplio`, 240 autos). Comando `autto demo` y modo demo público (`AUTTO_DEMO`) con acceso directo al panel, aviso de datos ficticios, reinicio periódico y página de créditos.
- Theme Vitrina: template `page.html` para páginas de contenido.
- `AUTTO_CLIENT_IP_HEADER`: toma la IP del visitante de la cabecera de un proxy de confianza, para que el límite de intentos sea por visitante y no por proxy.
- Guía de despliegue en Railway (docs/operacion.md).

### Cambiado

- La clave de las fotos solo es única para las fotos subidas: las del paquete de demo se comparten entre autos (migración 00003).

## [0.1.0] - 2026-12-03

### Agregado

- **Catálogo:** vehículos con marca y modelo (30 marcas y sus modelos precargados para Chile), versión, año, kilometraje, precio en CLP y UF opcional, ficha técnica, equipamiento y estados (borrador, disponible, reservado, vendido) con fechas de publicación y venta.
- **Fotos:** subida múltiple, rotación EXIF, variantes WebP de 400/800/1600 px, orden con arrastrar y soltar, portada.
- **Sitio público** con el theme **Vitrina**: inicio, listado con filtros en URLs limpias (`/autos/toyota/rav4`), ficha con galería, WhatsApp con mensaje prellenado, autos similares, modo claro/oscuro y color de marca configurable.
- **SEO:** JSON-LD (`Car`, `AutoDealer`, `BreadcrumbList`), sitemap, canonical, Open Graph y redirecciones 301 de autos vendidos.
- **Panel** (`/admin/`): asistente de primera ejecución, listado con búsqueda y pestañas por estado, editor de vehículos, ajustes del sitio y usuarios con roles admin y vendedor.
- **Seguridad:** argon2id, sesiones con hash, protección CSRF, límite de intentos de login y cabeceras de seguridad.
- **Instalación:** binario único con HTTPS automático, instalador `curl | sh` con servicio systemd endurecido, imagen Docker distroless y releases con GoReleaser.
- **Documentación:** resumen ejecutivo, arquitectura, desarrollo, API, themes, operación y ADRs.

[Sin publicar]: https://github.com/chichorivera/autto/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/chichorivera/autto/releases/tag/v0.1.0
