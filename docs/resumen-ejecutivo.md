# Autto: resumen ejecutivo

*Diciembre 2026 · versión 0.1*

## En una frase

Autto le da a cualquier automotora un sitio web propio, rápido y bien diseñado, que se instala con un comando y se administra sin conocimientos técnicos.

## El problema

Las automotoras pequeñas y medianas venden en portales de terceros y en redes sociales, pero su sitio propio suele ser el eslabón débil:

- **Sitios lentos o desactualizados.** Plantillas de WordPress con plugins de inventario, pesadas en móvil, que nadie actualiza porque publicar un auto es engorroso.
- **Dependencia de los portales.** El comprador llega al aviso, no a la marca. La automotora paga por visibilidad y no construye audiencia ni posicionamiento propio en Google.
- **Doble trabajo.** El mismo auto se publica a mano en varios lugares, con fotos y datos que se desincronizan.
- **Pocas alternativas intermedias.** Entre «hacerlo yo con una plantilla» y «contratar una agencia» casi no hay opciones con buen diseño, buen SEO y costo bajo.

> Estas observaciones son hipótesis de producto. Validarlas con entrevistas a 10–15 automotoras es la primera tarea comercial (ver [Próximos pasos](#próximos-pasos)).

## La propuesta

| Para la automotora | Cómo lo resuelve Autto |
|---|---|
| Un sitio que se ve profesional desde el primer día | Theme «Vitrina» diseñado a medida del rubro: fotos protagonistas, ficha con los datos que el comprador mira primero y WhatsApp siempre a mano |
| Publicar rápido | Panel pensado para el vendedor: arrastrar fotos, marcar equipamiento con un clic y publicar. Objetivo: menos de 3 minutos por auto |
| Aparecer en Google | Páginas renderizadas en el servidor, datos estructurados de vehículo y oferta, URLs limpias por marca y modelo, sitemap automático |
| Recibir consultas | Botón de WhatsApp con el auto, su precio y el enlace ya escritos en el mensaje |
| No depender de nadie | Software open source, datos en un solo archivo respaldable, sin mensualidades obligatorias |
| Costo bajo | Corre en un VPS de bajo costo; no requiere hosting especializado ni licencias |

## Diferenciadores

| Alternativa | Limitación | Autto |
|---|---|---|
| Portales (Chileautos, Mercado Libre, Yapo) | El tráfico y la marca son del portal | Sitio y audiencia propios; la sincronización con Mercado Libre está en el roadmap (v0.3) |
| WordPress + plugin de inventario | Lento, frágil, requiere mantenimiento y conocimientos | Un binario, cero plugins de terceros, actualizaciones con un comando |
| Agencia a medida | Caro y lento de cambiar | Diseño premium de serie, personalizable por theme y color de marca |
| SaaS vertical extranjero | Precios en dólares, no adaptado a Chile (UF, patentes, marcas locales) | Hecho para Chile: precios en CLP/UF, patente parcial, marcas y modelos locales precargados |

## Estado actual: v0.1 funcional

Construido y verificado (pruebas automáticas e inspección visual en escritorio y móvil):

- **Sitio público completo:** inicio, listado con filtros, ficha de vehículo, páginas de error, modo claro/oscuro, adaptado a pantallas desde 360 px.
- **Panel de administración:** asistente inicial, gestión de vehículos con fotos, ajustes del sitio y usuarios con roles (administrador y vendedor).
- **Fotos optimizadas** automáticamente a WebP en tres tamaños.
- **SEO técnico** completo para fichas y listados.
- **Seguridad:** contraseñas con argon2id, protección CSRF, límite de intentos de login y servicio de sistema con privilegios mínimos.
- **Distribución:** instalador de un comando, imagen Docker, binarios para Linux y macOS, integración continua.

Pendiente de medir: puntaje Lighthouse (objetivo ≥ 95 en móvil) y el tiempo real de publicación con usuarios.

## Roadmap

| Versión | Contenido | Estado |
|---|---|---|
| **v0.1** | Catálogo, fotos, sitio público con theme Vitrina, panel, instalador | ✅ Listo |
| **v0.2** | Páginas editables (nosotros, financiamiento), bandeja de consultas con aviso por email, respaldos desde el panel | Siguiente |
| **v0.3** | Sincronización de entrada con Mercado Libre (precio, estado, fotos) | Planificado |
| **v1.0** | Sistema de themes y plugins con API estable, documentación pública, demo en línea | Planificado |
| **v2** | Plugins oficiales: simulador de crédito, publicar en Mercado Libre, feed Chileautos, comparador, alertas de precio, CRM, multi-sucursal. Marketplace de themes y plugins | Visión |

Fuera de alcance por ahora: pagos en línea, multi-idioma y modalidad SaaS multi-tenant.

## Modelo de negocio (opciones a evaluar)

El núcleo es gratuito y open source. Las fuentes de ingreso posibles, no excluyentes, son:

1. **Autto Cloud:** hosting administrado con dominio, respaldos y actualizaciones incluidos, con mensualidad fija.
2. **Instalación y puesta en marcha:** servicio único de configuración, carga inicial del stock y personalización de marca.
3. **Plugins y themes premium:** Mercado Libre bidireccional, multi-sucursal y themes alternativos.
4. **Producto hermano para inmobiliarias**, reutilizando el mismo núcleo.

## Riesgos principales

| Riesgo | Mitigación |
|---|---|
| La automotora no tiene quién instale un servidor | Autto Cloud o instalación como servicio; Docker para proveedores de hosting |
| Los portales siguen concentrando la demanda | Posicionar Autto como complemento (sitio propio + sync con portales), no como reemplazo |
| La API de Mercado Libre cambia o limita el acceso | Sync aislada en un módulo; el sitio funciona sin ella |
| Proyecto open source sin comunidad | Licencia y documentación claras, demo pública y plugins oficiales que muestren el valor |

## Decisiones pendientes

1. **Licencia:** MIT (adopción máxima) o AGPL (protege una futura oferta cloud de competidores). Hoy el repositorio usa MIT de forma provisoria.
2. **Hosting compartido (cPanel):** ¿soportarlo o limitarse a VPS y Docker?
3. **Autto Cloud:** ¿se ofrece y cuándo?
4. **Inmobiliarias:** ¿núcleo compartido (monorepo) o fork?

## Métricas de éxito

| Métrica | Objetivo |
|---|---|
| Tiempo de instalación en un VPS limpio | < 2 minutos |
| Tiempo para publicar un auto con fotos | < 3 minutos |
| Lighthouse móvil | ≥ 95 |
| Estabilidad visual (CLS) | < 0,05 |
| Automotoras usando Autto en producción | 5 pilotos antes de v1.0 |

## Próximos pasos

1. Publicar el repositorio y la primera versión (v0.1.0) con binarios e imagen Docker.
2. Medir Lighthouse y tiempos de publicación con datos reales.
3. Conseguir 3–5 automotoras piloto e instalarles Autto con su stock real.
4. Decidir la licencia antes de recibir contribuciones externas.
5. Construir v0.2 (consultas y páginas) con lo que pidan los pilotos.
