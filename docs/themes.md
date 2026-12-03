# Crear un theme

Un theme es una carpeta con templates `html/template` de Go, assets y un `theme.json`. Puede ser completo o sobrescribir solo algunas piezas de **Vitrina**, el theme oficial, y heredar el resto.

## Estructura

```
mi-theme/
├── theme.json            # obligatorio
├── templates/
│   ├── layout.html       # {{define "layout"}} — esqueleto de toda página
│   ├── home.html         # {{define "content"}} — inicio
│   ├── listing.html      # listado /autos
│   ├── vehicle.html      # ficha /auto/{slug}-{id}
│   ├── error.html        # 404 y 500
│   └── partials/*.html   # bloques reutilizables ({{define "nombre"}})
└── assets/               # se sirve en /theme/assets/
```

Instala el theme copiando la carpeta a `<AUTTO_DATA_DIR>/themes/mi-theme` y fijando `"theme": "mi-theme"` en los ajustes. Cada archivo que falte se toma de Vitrina.

## theme.json

```json
{
  "name": "mi-theme",
  "title": "Mi theme",
  "version": "0.1.0",
  "author": "Tu nombre",
  "description": "Una línea sobre su estilo.",
  "settings": [
    { "key": "colorScheme", "label": "Modo de color", "type": "select", "default": "auto", "options": ["auto", "light", "dark"] },
    { "key": "showBrands", "label": "Mostrar marcas en el inicio", "type": "boolean", "default": true }
  ]
}
```

Los `settings` llegan a los templates como `.Settings.<key>`. En v1.0 el panel los mostrará como formulario.

## Datos disponibles

Todas las páginas reciben un `themes.View`:

| Campo | Tipo | Páginas |
|---|---|---|
| `.Site` | ajustes del sitio (`.Name`, `.BrandColor`, `.WhatsApp`, `.Phone`, `.Address`, `.HeroTitle`…) | todas |
| `.Meta` | `.Title`, `.Description`, `.Canonical`, `.OGImage`, `.NoIndex`, `.JSONLD` | todas |
| `.Menu` | `[]{Label, URL, Active}` | todas |
| `.Settings` | ajustes del theme | todas |
| `.Featured`, `.Latest` | `[]Vehicle` | inicio |
| `.Brands` | `[]{Name, Slug, Count}` con stock publicado | inicio |
| `.Vehicles` | `{Items, Total, Page, TotalPages, HasPrev, HasNext}` | inicio (total), listado |
| `.Filters` | filtro activo: `.Brand`, `.PriceMax`, `.Path`, `.WithPage n`, `.ActiveCount` | listado |
| `.Options` | valores para filtros: `.Brands`, `.Models`, `.Bodies`, `.Fuels`, `.Sorts`… | inicio, listado |
| `.Heading` | «Toyota RAV4 usados» | listado |
| `.Vehicle` | `*Vehicle` | ficha |
| `.Similar` | `[]Vehicle` | ficha |
| `.WhatsAppURL`, `.ShareURL` | enlaces listos | ficha |
| `.Status`, `.Message` | código y mensaje | error |

### Vehicle

Campos: `.ID`, `.BrandName`, `.ModelName`, `.Version`, `.Year`, `.Km`, `.Price`, `.PriceUF`, `.Color`, `.Doors`, `.EngineCC`, `.Description`, `.Equipment`, `.Status`, `.Featured`, `.Photos`.

Métodos: `.Title` («Toyota RAV4»), `.FullTitle` («Toyota RAV4 XLE 2021»), `.Path`, `.Cover`, `.PublicPlate`, `.FuelLabel`, `.TransmissionLabel`, `.BodyLabel`, `.DrivetrainLabel`, `.StatusLabel`.

## Funciones

| Función | Ejemplo | Resultado |
|---|---|---|
| `money` | `{{money .Price}}` | `$21.990.000` |
| `km` | `{{km .Km}}` | `48.200 km` |
| `number` | `{{number .EngineCC}}` | `1.987` |
| `uf` | `{{uf .PriceUF}}` | `UF 512,40` |
| `img` | `{{img .Cover "800"}}` | URL de la variante de 800 px (o el placeholder) |
| `srcset` | `srcset="{{srcset .Cover}}"` | variantes con su ancho real |
| `asset` | `{{asset "css/app.css"}}` | `/theme/assets/css/app.css?v=1a2b3c4d` (caché inmutable) |
| `brandVars` | `<style>:root{ {{brandVars .Site.BrandColor}} }</style>` | `--brand` y `--on-brand` con contraste AA |
| `jsonld` | `{{range .Meta.JSONLD}}{{jsonld .}}{{end}}` | `<script type="application/ld+json">` |
| `paragraphs` | `{{paragraphs .Description}}` | texto plano → `<p>` escapados |
| `plural` | `{{plural .Vehicles.Total "auto" "autos"}}` | singular o plural |
| `dict`, `list`, `seq`, `add`, `sub` | utilidades para partials y bucles | |
| `t` | `{{t "Buscar"}}` | reservado para multi-idioma (hoy devuelve el texto) |

## Recomendaciones

- **El layout define todo el `<head>`.** Incluye `.Meta`, el canonical, Open Graph y `{{range .Meta.JSONLD}}`: es lo que hace que el sitio rinda en Google.
- **Las fotos son las protagonistas.** Usa una relación de aspecto fija (4:3) con `width`/`height` para evitar saltos de diseño (CLS), y `loading="lazy"` salvo en la primera imagen visible.
- **Hay un solo color de marca.** Deriva el resto con `color-mix()` desde `--brand` y no fijes colores de la automotora en el CSS.
- **Prueba en 360 px.** Es el ancho de muchos teléfonos Android de gama media.
- **Revisa Vitrina** (`themes/vitrina`) como referencia: `src/app.css` documenta su sistema de diseño.
