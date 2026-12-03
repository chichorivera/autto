# Contribuir a Autto

¡Gracias por el interés! Autto busca ser el mejor software para sitios de automotoras de Chile, y eso se logra con código simple y bien probado.

## Antes de empezar

- **Bugs:** abre un issue con los pasos para reproducirlo, qué esperabas y qué pasó. Si es visual, agrega una captura y el ancho de pantalla.
- **Funcionalidades:** abre un issue para conversarlo antes de escribir código. Revisa el roadmap en el [resumen ejecutivo](docs/resumen-ejecutivo.md#roadmap) por si ya está planificada.
- **Vulnerabilidades:** no abras un issue público; escribe a los mantenedores por un canal privado.

## Flujo

1. Haz un fork y crea una rama: `feat/filtro-por-color`, `fix/orden-fotos`.
2. Prepara el entorno con la [guía de desarrollo](docs/desarrollo.md) (`make deps && make dev`).
3. Haz cambios pequeños y enfocados, con pruebas.
4. `make check` debe pasar sin hallazgos: es lo mismo que corre la CI.
5. Abre el PR explicando **qué** cambia y **por qué**; si toca diseño, incluye capturas a 360 px y 1440 px.

## Estándares

- Commits con [Conventional Commits](https://www.conventionalcommits.org/es/) en español.
- Las convenciones de Go y TypeScript están en [docs/desarrollo.md](docs/desarrollo.md#convenciones-de-código).
- Las decisiones de arquitectura nuevas se documentan como ADR en [docs/adr](docs/adr/).
- Los textos para usuarios se escriben en español de Chile, claros y sin tecnicismos.

## Licencia

Al contribuir aceptas que tu código se publique bajo la [licencia MIT](LICENSE) del proyecto.
