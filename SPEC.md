# Autto — Especificación v0.1

> Software open source para crear y administrar el sitio web de una automotora: CMS para contenido estático + catálogo de vehículos + sincronización con Mercado Libre. Se instala con un solo comando.

Landing: https://autto.jjrc.dev · Autor: Javier Rivera ([jjrc.dev](https://jjrc.dev))

---

## 1. Principios

1. **Un comando y listo.** `curl -fsSL https://autto.jjrc.dev/install.sh | sh` deja un sitio funcionando con HTTPS en un VPS limpio en menos de 2 minutos.
2. **Hermoso por defecto.** Si no se personaliza nada, el sitio debe verse mejor que el de la competencia. El diseño es una funcionalidad.
3. **Rápido y bueno para SEO.** El HTML se genera en el servidor, Lighthouse ≥ 95 en móvil y datos estructurados en cada vehículo.
4. **Simple para la automotora.** Un vendedor sin conocimientos técnicos publica un auto en menos de 3 minutos.
5. **Extensible sin forks.** Themes y plugins se instalan desde el panel y no se toca el core.
6. **Sin WordPress.** Stack moderno y con pocas dependencias.

---

## 2. Stack

| Capa | Elección | Motivo |
|---|---|---|
| Backend | **Go 1.23+**, router `chi` | Binario único y multiplataforma, consume poca memoria |
| Base de datos | **SQLite** (`modernc.org/sqlite`, sin CGO). Postgres opcional | Cero configuración: un solo archivo, backup trivial |
| Migraciones | `goose`, embebidas con `go:embed` | Se aplican solas al arrancar |
| Sitio público | Themes con `html/template` + **Tailwind** (CSS precompilado por theme) + **Alpine.js** para la interactividad | SSR real, sin hidratación pesada |
| Panel admin | **React + Vite + TypeScript + Tailwind + shadcn/ui**, componentes de **21st.dev**. Build embebido en el binario | UI moderna y bonita, sin servidor Node en producción |
| Imágenes | Redimensionado + **WebP** al subir (`gen2brain/webp`, sin CGO). Disco local o S3/R2 | Las fotos pesan poco sin que el usuario haga nada |
| HTTPS | `certmagic` (Let's Encrypt) integrado en el binario | No hay que instalar Caddy ni Nginx |
| Plugins | Hooks en **JavaScript** con `goja` (modelo PocketBase). WASM (Extism) evaluado para v3 | Fácil de escribir y en un sandbox |
| Auth | Sesiones con cookie, hashing argon2id, 2FA TOTP opcional | |
| Anti-spam | Cloudflare Turnstile + rate limit | |
| Distribución | GoReleaser → binarios linux/amd64, linux/arm64, darwin, imagen Docker | |
| Licencia | **MIT** (pendiente de confirmar vs AGPL) | |

---

## 3. Arquitectura

```
                ┌────────────────────────────┐
 Admin (React) ─┤                            ├─ SQLite (autto.db)
 Themes ────────┤   autto  (binario Go)      ├─ /storage (fotos) | S3/R2
 Plugins (JS) ──┤   HTTP + HTTPS automático  ├─ API Mercado Libre (OAuth)
                └────────────────────────────┘
```

Todo vive en un directorio de datos:

```
/var/lib/autto/
├── autto.db
├── storage/          # imágenes originales y variantes
├── themes/           # themes instalados (el default viene embebido)
├── plugins/          # plugins instalados
├── backups/
└── autto.env
```

### Estructura del repo

```
autto/
├── cmd/autto/            # main: serve, install, backup, update, user
├── internal/
│   ├── app/              # wiring, config
│   ├── http/             # handlers públicos y API admin (/api/admin/*)
│   ├── catalog/          # vehículos, marcas, modelos, búsqueda
│   ├── cms/              # páginas, bloques, banners, menús
│   ├── leads/
│   ├── media/            # subida, variantes, storage drivers
│   ├── mercadolibre/     # OAuth, importación, sync, webhooks
│   ├── themes/           # carga, render, instalación zip
│   ├── plugins/          # runtime goja, registro de hooks
│   ├── seo/              # sitemap, schema.org, OG
│   └── db/               # migraciones, queries
├── admin/                # SPA React (Vite) → build a internal/http/admin_dist
├── themes/default/       # theme oficial "Vitrina"
├── install/install.sh
├── docs/
└── SPEC.md
```

---

## 4. Funcionalidad — v1 (MVP)

### Catálogo
- **Vehículo**: marca, modelo, versión, año, km, precio CLP (UF opcional), combustible, transmisión, carrocería, tracción, color, puertas, motor (cc), patente (privada o mostrada parcialmente), descripción enriquecida, equipamiento (checklist), estado (`borrador | disponible | reservado | vendido`), destacado, fecha de publicación.
- Marcas y modelos precargados para el mercado chileno, editables.
- **Fotos**: subida múltiple con arrastrar y soltar, reordenar, foto de portada, marca de agua opcional, variantes 400/800/1600 px en WebP.
- Duplicar vehículo (para autos parecidos).
- Si el auto está vendido, se mantiene unos días con la cinta "Vendido" y después sale del listado sin perder la URL (301 a búsqueda similar).

### Sitio público
- Home configurable: hero, destacados, búsqueda rápida, marcas, testimonios y CTA de financiamiento.
- Listado con filtros (marca, modelo, precio, año, km, carrocería, transmisión, combustible), orden y paginación. Los filtros quedan reflejados en la URL.
- URLs: `/autos`, `/autos/{marca}`, `/autos/{marca}/{modelo}`, `/auto/{slug}-{id}`.
- Ficha: galería tipo lightbox, especificaciones, botón de WhatsApp con mensaje prellenado (marca, modelo y link), formulario de contacto, compartir y vehículos similares.
- Páginas del CMS: nosotros, financiamiento, contacto y las que se creen.

### CMS
- Páginas con editor por bloques simple (texto, imagen, galería, CTA, mapa, FAQ).
- Banners del home, menú principal y footer.
- Ajustes del sitio: nombre, logo, favicon, color de marca, WhatsApp, teléfono, email, dirección, horarios, mapa y redes sociales.

### Leads
- Bandeja en el admin con estado (`nuevo | contactado | cerrado`), vehículo asociado y origen.
- Aviso por email (SMTP configurable) y exportación a CSV.

### Mercado Libre (sync de entrada)
- Conexión por OAuth desde el admin.
- Importación inicial de las publicaciones activas de la categoría vehículos.
- Sincronización de precio, estado, fotos y atributos mediante notificaciones de ML y una tarea periódica de respaldo.
- Cada vehículo guarda `ml_item_id` y la fecha de su último sync. Los campos editados a mano se pueden "bloquear" para que el sync no los sobrescriba.

### Usuarios
- Roles: `admin` (todo) y `vendedor` (vehículos y leads).

### SEO
- Sitemap automático, robots.txt, canonical.
- JSON-LD `Car`/`Vehicle` + `Offer` en cada ficha y `AutoDealer` en el home.
- Open Graph con la foto de portada.

### Operación
- Backup en un zip (base de datos y storage) desde el admin o con `autto backup`.
- `autto update`: descarga la nueva versión, la reemplaza y aplica las migraciones.

---

## 5. Themes

Un theme es una carpeta (o un zip instalable desde el admin):

```
themes/vitrina/
├── theme.json        # nombre, versión, autor, ajustes configurables
├── templates/
│   ├── layout.html
│   ├── home.html
│   ├── listing.html
│   ├── vehicle.html
│   ├── page.html
│   └── partials/
├── assets/           # css (Tailwind compilado), js, fuentes, imágenes
└── screenshot.webp
```

- `theme.json` declara **ajustes** (colores, tipografía, layout del hero, etc.) que el admin muestra como formulario.
- Un theme puede sobrescribir solo algunos templates y heredar el resto del default.
- Datos disponibles en los templates: `.Site`, `.Vehicle`, `.Vehicles`, `.Filters`, `.Page`, `.Menu`, `.Settings` y helpers (`money`, `km`, `img "800"`, `t`).
- El theme default **"Vitrina"** es la vara de calidad: tiene que verse premium desde la instalación.

---

## 6. Plugins

Un plugin es una carpeta con `plugin.json` + archivos `.js` que corren en `goja` dentro de un sandbox:

```js
// plugins/simulador-credito/main.js
autto.settings({ tasaAnual: { type: "number", default: 24.9 } });

autto.onRender("vehicle.sidebar", (ctx) => {
  return autto.partial("simulador.html", { precio: ctx.vehicle.price });
});

autto.onLeadCreated((lead) => {
  autto.http.post(autto.setting("webhookUrl"), lead);
});
```

**API de hooks v1**
- Eventos: `onVehicleSaved`, `onVehicleSold`, `onLeadCreated`, `onSyncFinished`.
- Slots de render: `head`, `home.sections`, `vehicle.sidebar`, `vehicle.after`, `footer`.
- Rutas: `autto.route("GET", "/simulador", handler)`.
- Ajustes del plugin, que se muestran como formulario en el admin.
- Permisos que el plugin declara en `plugin.json` (`http`, `leads:read`, etc.) y el admin aprueba al instalar.

**Plugins oficiales previstos (v2)**: simulador de crédito + UF, publicar en Mercado Libre (sync de salida), feed Chileautos / importación CSV, comparador y favoritos, alertas de baja de precio, webhook a CRM / n8n, multi-sucursal.

---

## 7. Instalación

```bash
curl -fsSL https://autto.jjrc.dev/install.sh | sh
```

El script:
1. Detecta el sistema operativo y la arquitectura y descarga el binario de GitHub Releases (verifica el checksum).
2. Crea el usuario `autto`, `/var/lib/autto` y el servicio systemd.
3. Pregunta el dominio (o usa la IP) y arranca con HTTPS automático.
4. Muestra la URL del **asistente web** (`/setup`): crear admin, datos de la automotora, color y logo, conectar Mercado Libre (opcional).

Alternativas:
- `docker run -d -p 80:80 -p 443:443 -v autto:/data ghcr.io/jjrc/autto`
- `docker compose up -d` con el `compose.yml` del repo.
- Desarrollo local: `autto serve --dev`.

---

## 8. Diseño

- **Base visual**: Tailwind + shadcn/ui en el admin. Componentes de 21st.dev como fuente para hero, cards, filtros y galerías (portados a HTML + Alpine en los themes).
- **Tipografía**: una display con carácter para los títulos (por ejemplo Geist, Satoshi o Inter Display) y una sans legible para el cuerpo. Escala generosa y buen interlineado.
- **Fotos protagonistas**: cards con relación de aspecto fija, ficha con galería grande, lightbox con gestos táctiles.
- **Color**: un solo token de color de marca configurable, del que se derivan la paleta y los estados. Neutros cálidos. Modo claro/oscuro.
- **Movimiento**: microinteracciones sutiles (hover en cards, transiciones de filtros, skeletons). Nada de carruseles automáticos.
- **Móvil primero**: filtros en un bottom sheet y WhatsApp fijo en la ficha.
- **Admin**: limpio y rápido, atajos de teclado, carga de fotos por arrastrar y soltar, vista previa en vivo.
- **Criterios de aceptación**: Lighthouse ≥ 95 en móvil, contraste AA, CLS < 0.05.

---

## 9. Roadmap

- **v0.1**: catálogo, fotos, sitio público con theme Vitrina, admin básico, instalador.
- **v0.2**: CMS de páginas, leads, SEO completo, backups.
- **v0.3**: sync de entrada con Mercado Libre.
- **v1.0**: sistema de themes y plugins (API v1 congelada), docs, demo en `demo.autto.jjrc.dev`.
- **v2**: plugins oficiales (ver §6) y marketplace de themes/plugins.
- **Fuera de alcance por ahora**: pagos en línea, multi-idioma, SaaS multi-tenant.

---

## 10. Preguntas abiertas

- [ ] Licencia: ¿MIT o AGPL?
- [ ] ¿Soportar hosting compartido (cPanel) en algún momento o solo VPS/Docker?
- [ ] ¿"Autto Cloud" administrado como fuente de ingresos?
- [ ] ¿El producto hermano para inmobiliarias comparte core (monorepo) o es un fork?
