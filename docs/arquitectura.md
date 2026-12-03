# Arquitectura

Autto es **un solo binario Go** que sirve el sitio público (HTML renderizado en el servidor), la API JSON del panel y el panel mismo (SPA React embebido). Todo el estado vive en un directorio de datos.

```mermaid
flowchart LR
  subgraph Navegador
    V[Visitante]
    A[Panel React<br/>/admin/]
  end
  subgraph "autto (binario Go)"
    R[Router chi<br/>+ middleware]
    P[Handlers públicos<br/>internal/web/public.go]
    API[API del panel<br/>/api/admin/*]
    T[Renderer de themes<br/>internal/themes]
    C[catalog]
    AU[auth]
    S[settings]
    M[media]
  end
  subgraph "Directorio de datos"
    DB[(autto.db<br/>SQLite WAL)]
    ST[storage/<br/>fotos WebP]
  end
  V -->|HTML| R --> P --> T
  A -->|JSON| R --> API
  P & API --> C & S
  API --> AU & M
  C & AU & S --> DB
  M --> ST
```

## Principios de diseño

1. **Cero dependencias en producción.** SQLite embebido (sin CGO), HTTPS con certmagic, assets y panel dentro del binario. Instalar es copiar un archivo.
2. **SSR para el público, SPA para el panel.** El sitio necesita SEO y carga instantánea en móvil; el panel necesita interacción rica (arrastrar fotos, validación en vivo).
3. **Paquetes por dominio, no por capa.** `catalog` contiene tipos, validación y persistencia del inventario; los handlers HTTP son delgados.
4. **Errores tipados de dominio.** `catalog.ValidationError` (mapa campo → mensaje) y `catalog.ErrNotFound` se traducen a 422/404 en un solo lugar (`web/respond.go`).

## Paquetes

| Paquete | Responsabilidad |
|---|---|
| `cmd/autto` | CLI: `serve`, `user create`, `user password`, `demo`, `version` |
| `internal/app` | Configuración (`AUTTO_*`), ensamblado de dependencias, arranque HTTP/HTTPS y tareas periódicas |
| `internal/db` | Apertura de SQLite con pragmas, migraciones `goose` embebidas, helper de transacciones |
| `internal/catalog` | Vehículos, marcas, modelos, fotos; filtros reflejados en URL; búsqueda paginada |
| `internal/media` | Procesamiento de imágenes (EXIF, redimensionado, WebP) y `Storage` (local; S3 previsto) |
| `internal/auth` | Usuarios, roles, hashing argon2id, sesiones |
| `internal/settings` | Ajustes del sitio (JSON en tabla `settings`) con caché en memoria |
| `internal/seo` | JSON-LD (`Car`, `AutoDealer`, `BreadcrumbList`) y sitemap |
| `internal/themes` | Carga de themes por capas, funciones de template, render a buffer |
| `internal/demo` | Automotora de ejemplo: paquete de datos, generación determinista del stock, carga y reinicio del modo demo |
| `internal/web` | Router, middleware, handlers públicos, API del panel, asistente `/setup`, SPA embebido |
| `themes/` | Theme oficial **Vitrina** embebido (`go:embed`) |
| `admin/` | Código fuente del panel; su build va a `internal/web/admin_dist` |

## Rutas

| Ruta | Descripción |
|---|---|
| `/` | Inicio |
| `/autos`, `/autos/{marca}`, `/autos/{marca}/{modelo}` | Listado. Los filtros viajan en la query (`precio_max`, `carroceria`, `orden`, `pagina`…). Un `GET /autos?marca=x` redirige a `/autos/x` |
| `/auto/{slug}-{id}` | Ficha. Si el slug cambió → 301 a la URL vigente. Vendido hace más de `soldDays` → 301 al listado del modelo |
| `/sitemap.xml`, `/robots.txt`, `/healthz` | SEO y monitoreo |
| `/theme/assets/*` | Assets del theme (caché inmutable con `?v=hash`) |
| `/media/*` | Fotos (claves aleatorias, caché inmutable) |
| `/api/setup` | Asistente de primera ejecución (solo sin usuarios) |
| `/demo/creditos`, `/api/demo/session` | Solo en modo demo ([Demo](demo.md)) |
| `/api/admin/*` | API del panel ([referencia](api.md)) |
| `/admin/*` | SPA del panel |

## Modelo de datos

```mermaid
erDiagram
  brands ||--o{ models : tiene
  brands ||--o{ vehicles : ""
  models ||--o{ vehicles : ""
  vehicles ||--o{ vehicle_photos : "ON DELETE CASCADE"
  users ||--o{ sessions : "ON DELETE CASCADE"
  vehicles {
    int id PK
    text slug
    int price "CLP"
    real price_uf "opcional"
    text status "borrador|disponible|reservado|vendido"
    text equipment "JSON"
    text published_at
    text sold_at
    text ml_item_id "sync Mercado Libre (v0.3)"
    text locked_fields "JSON"
  }
  vehicle_photos {
    text key "prefijo en storage"
    int position "0 = portada"
  }
  settings {
    text key PK
    text value "JSON"
  }
```

- Los enumerados (`status`, `fuel`, `body`…) se validan dos veces: en Go (`Vehicle.Validate`) y con `CHECK` en SQLite.
- Las fechas se guardan como texto RFC 3339 en UTC.
- `published_at` se fija la primera vez que el auto deja de ser borrador; `sold_at` al pasar a vendido y se limpia si vuelve a otro estado.
- Las migraciones están en `internal/db/migrations` y se aplican solas al arrancar.

## Fotos

Al subir, `media.Processor`:

1. Lee hasta 25 MB y decodifica JPG, PNG, GIF o WebP.
2. Lee la orientación EXIF (las fotos de celular vienen rotadas) y la aplica.
3. Genera variantes WebP de 400, 800 y 1600 px de ancho (calidad 78), **sin agrandar** imágenes más pequeñas.
4. Las guarda como `v/{vehicleID}/{id-aleatorio}-{ancho}.webp`.

El theme usa `srcset` con los anchos reales, así el navegador descarga la variante justa.

## Themes

El renderer combina capas de archivos (`overlayFS`): el theme instalado primero y Vitrina después. Un theme puede sobrescribir solo `vehicle.html` y heredar todo lo demás. Cada página se compila como `layout.html` + `partials/*.html` + `{página}.html` y se ejecuta a un buffer, para no enviar HTML a medias si falla. Ver [Themes](themes.md).

## Seguridad

| Amenaza | Medida |
|---|---|
| Contraseñas filtradas | argon2id (m = 19 MiB, t = 2, p = 1; parámetros OWASP), largo mínimo de 10 |
| Robo de sesión | Token aleatorio de 256 bits; en la base se guarda solo su SHA-256. Cookie `HttpOnly`, `SameSite=Lax` y `Secure` con HTTPS |
| CSRF | `http.CrossOriginProtection` (Go ≥ 1.25) en `/api`, que rechaza peticiones mutantes de otros orígenes vía `Sec-Fetch-Site`/`Origin` |
| Fuerza bruta | 10 intentos de login por minuto por IP. **No** se confía en `X-Forwarded-For` (sería falsificable) |
| Enumeración de usuarios | Mismo error y mismo costo de cálculo para email inexistente o clave incorrecta |
| Inyección SQL | Consultas parametrizadas; las únicas concatenaciones son fragmentos fijos con `?` (documentadas con `nolint`) |
| XSS | `html/template` con escape contextual; la descripción se escapa antes de convertir saltos de línea |
| Path traversal | Las claves de storage se normalizan con `filepath.Clean` dentro de la raíz |
| Host header injection | Si no hay URL configurada, el `Host` se valida con una lista de caracteres permitidos |
| Servidor comprometido | systemd con `NoNewPrivileges`, `ProtectSystem=strict` y solo `CAP_NET_BIND_SERVICE`; Docker distroless sin root |

## Rendimiento

- HTML con compresión gzip; assets y fotos con `Cache-Control: immutable`.
- Fuente variable única (90 KB, subconjunto latino) precargada; CSS de 42 KB minificado.
- Alpine.js (15 KB gzip) solo para galería, filtros móviles y compartir.
- La primera foto de la ficha y del hero lleva `fetchpriority="high"`; el resto, `loading="lazy"`.
- SQLite en modo WAL con `busy_timeout`; las fotos de un listado se cargan en una sola consulta.

Pendiente: medición sistemática con Lighthouse en la CI.
