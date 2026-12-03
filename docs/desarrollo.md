# Guía de desarrollo

## Requisitos

| Herramienta | Versión | Para qué |
|---|---|---|
| Go | ≥ 1.25 | Backend (usa `http.CrossOriginProtection` y la directiva `ignore` de `go.mod`) |
| Node | ≥ 22 | Compilar el CSS del theme y el panel |
| golangci-lint | v2 | Linters de Go |
| shellcheck | cualquiera | Revisar `install/install.sh` |

## Primeros pasos

```bash
git clone https://github.com/chichorivera/autto && cd autto
make deps
make dev
```

`make dev` levanta tres procesos y los detiene juntos con Ctrl+C:

| Proceso | URL | Recarga |
|---|---|---|
| `autto serve --dev` | http://localhost:8080 | Templates del theme en cada petición (el código Go requiere reiniciar) |
| Vite (panel) | http://localhost:5173/admin/ | HMR; la API se redirige a :8080 |
| Tailwind (theme) | — | Recompila `assets/css/app.css` al guardar |

En la primera visita a `/admin/` aparece el asistente para crear el administrador. Los datos de desarrollo quedan en `./data` (ignorado por git).

## Tareas

```
make help      lista todo
make check     linters + pruebas (igual que la CI)
make test      go test -race ./...
make lint      golangci-lint + typecheck y eslint del panel
make fmt       gofumpt + goimports
make build     binario completo en bin/autto
make snapshot  release local con GoReleaser
```

## Estructura

Ver [Arquitectura](arquitectura.md#paquetes). Reglas prácticas:

- **Un paquete por dominio.** Una funcionalidad nueva (p. ej. `leads`) va en `internal/leads` con sus tipos, validación y store; los handlers HTTP solo traducen.
- **Migraciones nuevas**, nunca editar las existentes: `internal/db/migrations/0000N_descripcion.sql` con secciones `-- +goose Up` y `-- +goose Down`.
- **Errores de validación** como `catalog.ValidationError{"campo": "Mensaje para el usuario"}`: el panel los muestra junto al campo.
- **Textos en español de Chile**, en tono directo y sin disculpas. Los errores explican qué pasó y cómo resolverlo.

## Convenciones de código

### Go

- Formato: `gofumpt` + `goimports` con el prefijo local `github.com/chichorivera/autto`.
- Comentarios y documentación en español; identificadores en inglés.
- Todo lo exportado lleva comentario de documentación.
- `context.Context` como primer parámetro en todo lo que toca la red o la base de datos.
- Errores envueltos con contexto: `fmt.Errorf("crear vehículo: %w", err)`.
- Un `//nolint` siempre lleva la regla y el motivo: `//nolint:gosec // G202: solo placeholders "?"`.

### TypeScript (panel)

- `strict`, `noUncheckedIndexedAccess`, sin `any` ni aserciones `!`.
- Reglas del React Compiler activas (`eslint-plugin-react-hooks` v7): nada de `setState` en efectos para sincronizar props. Se usa una `key` para reiniciar estado o se deriva durante el render.
- Estado del servidor con TanStack Query; las claves son `["vehicles", query]`, `["vehicle", id]`, etc.
- Componentes de UI propios en `src/components/ui` (estilo shadcn, sin dependencias de runtime).

### Commits

[Conventional Commits](https://www.conventionalcommits.org/es/) en español: `feat(admin): …`, `fix(vitrina): …`, `test: …`, `docs: …`, `build: …`, `chore: …`. El cuerpo explica el porqué.

## Pruebas

| Capa | Dónde | Qué cubre |
|---|---|---|
| Dominio | `internal/*/…_test.go` | Validación, filtros, slugs, fechas de estado, fotos, auth, formateo |
| Integración | `internal/web/web_test.go` | Flujo completo sobre HTTP: setup → crear auto → foto → páginas públicas → CSRF → borrador oculto |
| Imágenes | `internal/media/media_test.go` | EXIF, rotación, variantes sin agrandar, formatos inválidos |

Las pruebas usan SQLite real en directorios temporales (`t.TempDir()`), sin mocks de base de datos.

## Revisión visual

Antes de cerrar un cambio de diseño, revísalo a 360 px, 390 px y 1440 px, en modo claro y oscuro, y comprueba que no haya desborde horizontal (`document.documentElement.scrollWidth === clientWidth`).

## Publicar una versión

```bash
git tag v0.1.0 && git push origin v0.1.0
```

El workflow `release.yml` ejecuta GoReleaser: binarios linux/darwin × amd64/arm64, `checksums.txt` (que usa el instalador) e imagen `ghcr.io/chichorivera/autto` multi-arquitectura.
