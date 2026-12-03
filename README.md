# Autto

**Sitios web para automotoras, instalados con un solo comando.**

Autto es software open source para que una automotora publique su stock en un sitio propio, rápido y bien diseñado, y lo administre desde un panel simple. Un vendedor sin conocimientos técnicos publica un auto (fotos incluidas) en menos de tres minutos.

```bash
curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | sh
```

Deja el sitio funcionando en un VPS Linux limpio, con HTTPS automático, en un par de minutos.

---

## Qué incluye (v0.1)

| | |
|---|---|
| **Sitio público** | Inicio con destacados y búsqueda rápida, listado con filtros en la URL (`/autos/toyota/rav4?precio_max=…`), ficha con galería, tablero de datos, equipamiento y botón de WhatsApp con mensaje prellenado. Theme **Vitrina**, móvil primero, modo claro/oscuro. |
| **Panel** | Asistente de primera ejecución, listado por estado, editor con fotos por arrastrar y soltar, reordenar portada, checklist de equipamiento, duplicar autos, ajustes del sitio y usuarios con roles. |
| **Fotos** | Se corrige la orientación del celular y se generan variantes WebP de 400, 800 y 1600 px al subir. |
| **SEO** | HTML renderizado en el servidor, datos estructurados `Car` + `Offer`, `AutoDealer` y migas de pan, sitemap, robots, Open Graph, URLs canónicas y 301 para autos vendidos. |
| **Operación** | Un binario sin dependencias (SQLite embebido), HTTPS con Let's Encrypt integrado, servicio systemd endurecido, imagen Docker distroless. |

Lo que viene está en el [roadmap](docs/resumen-ejecutivo.md#roadmap).

## Instalación

**Servidor Linux (recomendado)**

```bash
curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | sh
```

El instalador pregunta el dominio (o usa la IP), crea el servicio y muestra la URL del asistente `/admin/`. Ver [Operación](docs/operacion.md) para configuración, respaldos y actualización.

**Docker**

```bash
AUTTO_DOMAIN=autos.midominio.cl docker compose up -d
```

## Desarrollo

Requisitos: Go ≥ 1.25, Node ≥ 22, `golangci-lint` v2.

```bash
make deps    # dependencias de Go y Node
make dev     # sitio en :8080 y panel con recarga en vivo en :5173/admin/
make check   # linters + pruebas (lo mismo que la CI)
make build   # binario completo en bin/autto
```

Guía completa en [docs/desarrollo.md](docs/desarrollo.md).

## Documentación

| Documento | Para quién |
|---|---|
| [Resumen ejecutivo](docs/resumen-ejecutivo.md) | Quien decide, invierte o vende el producto |
| [Arquitectura](docs/arquitectura.md) | Quien entiende o modifica el sistema |
| [Desarrollo](docs/desarrollo.md) | Quien contribuye código |
| [API del panel](docs/api.md) | Quien integra o extiende el panel |
| [Themes](docs/themes.md) | Quien diseña un theme |
| [Operación](docs/operacion.md) | Quien instala y mantiene un sitio |
| [Demo](docs/demo.md) | Quien quiere probar Autto con una automotora de ejemplo |
| [Decisiones (ADR)](docs/adr/) | Por qué el sistema es como es |
| [Especificación](SPEC.md) | Alcance funcional completo |
| [Contribuir](CONTRIBUTING.md) · [Cambios](CHANGELOG.md) | Comunidad y versiones |

## Licencia

[MIT](LICENSE) © Javier Rivera. La elección MIT frente a AGPL sigue abierta (ver [SPEC §10](SPEC.md#10-preguntas-abiertas)).
