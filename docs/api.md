# API del panel

API JSON que consume el panel (`/admin/`). Es interna en v0.x: puede cambiar entre versiones menores hasta v1.0.

## Convenciones

- Base: `/api/admin`. Cuerpos y respuestas en JSON (`application/json`), salvo la subida de fotos (`multipart/form-data`).
- **Autenticación:** cookie `autto_session` obtenida con `POST /session`.
- **CSRF:** las peticiones mutantes deben venir del mismo origen (el navegador envía `Sec-Fetch-Site: same-origin`). Desde scripts, envía `Origin` con la URL del sitio.
- **Errores:** siempre con la forma

  ```json
  { "error": "Revisa los campos marcados", "fields": { "year": "El año debe estar entre 1950 y 2027" } }
  ```

| Código | Significado |
|---|---|
| 200 / 201 / 204 | OK / creado / sin contenido |
| 400 | JSON mal formado o con campos desconocidos |
| 401 | Sin sesión o sesión vencida |
| 403 | El rol no alcanza, o la petición viene de otro origen |
| 404 | No existe |
| 409 | Conflicto (email ya registrado, instalación ya configurada) |
| 422 | Validación de negocio (ver `fields`) |
| 429 | Demasiados intentos de login |

## Asistente

| Método | Ruta | Cuerpo | Respuesta |
|---|---|---|---|
| GET | `/api/setup` | — | `{ "needed": true }` |
| POST | `/api/setup` | `{ name, email, password, siteName, whatsapp, brandColor }` | 201 `User` e inicia sesión. 409 si ya hay usuarios |

## Modo demo

Solo existen con `AUTTO_DEMO` activo. `GET /api/setup` responde además `{ "demo": true }`.

| Método | Ruta | Respuesta |
|---|---|---|
| POST | `/api/demo/session` | 200 `User` (rol vendedor) + cookie, sin contraseña. Comparte el límite de intentos del login |
| GET | `/api/admin/me` | Incluye `demo: { nextReset }` con la hora del próximo reinicio |

## Sesión

| Método | Ruta | Cuerpo | Respuesta |
|---|---|---|---|
| POST | `/session` | `{ email, password }` | 200 `User` + cookie |
| DELETE | `/session` | — | 204 |
| GET | `/me` | — | `{ user, site: { name, brandColor, url }, version }` |

## Vehículos

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/vehicles?estado=&q=&pagina=` | Página de 50, todos los estados. Acepta los filtros del listado público (`marca`, `precio_max`…) |
| POST | `/vehicles` | Crea; cuerpo `VehicleInput`. 201 `Vehicle` |
| GET | `/vehicles/{id}` | `Vehicle` con fotos |
| PUT | `/vehicles/{id}` | Reemplaza los campos editables; cuerpo `VehicleInput` |
| DELETE | `/vehicles/{id}` | Borra el vehículo y sus archivos. 204 |
| POST | `/vehicles/{id}/duplicate` | Copia como borrador, sin fotos ni patente. 201 `Vehicle` |
| GET | `/stats` | `{ byStatus: { borrador, disponible, reservado, vendido } }` |
| GET | `/options` | Valores válidos de los enumerados con su etiqueta |

`VehicleInput`:

```json
{
  "brandId": 28, "modelId": 118, "version": "XLE 2.0 AWD", "year": 2021,
  "km": 48200, "price": 21990000, "priceUf": null,
  "fuel": "bencina", "transmission": "automatica", "body": "suv", "drivetrain": "awd",
  "color": "Gris", "doors": 5, "engineCc": 1987,
  "plate": "ABCD12", "plateVisibility": "parcial",
  "description": "Único dueño…", "equipment": ["Cámara de retroceso"],
  "status": "disponible", "featured": true
}
```

| Campo | Valores |
|---|---|
| `status` | `borrador`, `disponible`, `reservado`, `vendido` |
| `fuel` | `bencina`, `diesel`, `hibrido`, `electrico`, `gas` |
| `transmission` | `manual`, `automatica` |
| `body` | `sedan`, `hatchback`, `suv`, `camioneta`, `station`, `coupe`, `convertible`, `furgon`, `minivan` |
| `drivetrain` | `4x2`, `4x4`, `awd` |
| `plateVisibility` | `oculta`, `parcial` (AB••12), `visible` |

Reglas: el modelo debe pertenecer a la marca; un auto que no es borrador necesita precio; el año va de 1950 al año siguiente.

## Fotos

| Método | Ruta | Descripción |
|---|---|---|
| POST | `/vehicles/{id}/photos` | `multipart/form-data` con uno o más campos `files` (máx. 30 por petición, 25 MB cada uno). Responde `{ added: Photo[], failed: [{ file, error }] }`; 201 si al menos una se guardó, 422 si ninguna |
| PUT | `/vehicles/{id}/photos/order` | `{ "ids": [12, 9, 10] }`: el primero queda como portada |
| PATCH | `/vehicles/{id}/photos/{photoId}` | `{ "alt": "Vista lateral" }` |
| DELETE | `/vehicles/{id}/photos/{photoId}` | 204 |

Las variantes se sirven en `/media/{key}-{400|800|1600}.webp`.

## Marcas y modelos

| Método | Ruta | Rol | Descripción |
|---|---|---|---|
| GET | `/brands` | todos | Todas las marcas |
| POST | `/brands` | admin | `{ "name": "Lynk & Co" }` |
| GET | `/brands/{id}/models` | todos | Modelos de la marca |
| POST | `/brands/{id}/models` | todos | `{ "name": "Corolla Cross" }` |

## Ajustes y usuarios (solo admin)

| Método | Ruta | Descripción |
|---|---|---|
| GET / PUT | `/settings` | Objeto `SiteSettings` completo (ver `internal/settings`) |
| GET | `/users` | Lista |
| POST | `/users` | `{ name, email, password, role: "admin" \| "vendedor" }`. 409 si el email existe |
