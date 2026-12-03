# Demo

Autto trae una automotora ficticia, **Autos Alerce**, para probar el producto sin cargar autos a mano. Sus modelos son populares en Chile y cada uno trae versiones, motor, transmisión, precio depreciado según el año y el kilometraje, equipamiento, patente con formato chileno y fotos reales con licencia libre.

Hay dos perfiles:

| Perfil | Autos | Para qué |
|---|---|---|
| `minimo` | ~12, escogidos a mano | Recorrer el sitio y el panel en un minuto |
| `amplio` | 240 | Ver filtros, paginación, marcas y rendimiento con un stock real |

## Probarlo en tu computador

```bash
autto demo -perfil amplio      # descarga el paquete (~100 MB) y carga el stock
autto user create -email tu@correo.cl -name Tú   # para entrar al panel
autto serve
```

La primera carga procesa las fotos (unos minutos); las siguientes tardan segundos. `autto demo` reemplaza **todos** los autos de la base: si ya hay autos, pide `-forzar`.

## Demo público

Con `AUTTO_DEMO` el servidor queda en modo demo:

```bash
AUTTO_DEMO=amplio AUTTO_DOMAIN=demo.autto.jjrc.dev autto serve
```

| Comportamiento | Detalle |
|---|---|
| Carga y reinicio | Carga el perfil al arrancar y vuelve al estado inicial cada `AUTTO_DEMO_RESET` (1 h por defecto) |
| Aviso | Una franja en todas las páginas dice que es un demo y que los datos son ficticios |
| Buscadores | `noindex` en todas las páginas y `robots.txt` con `Disallow: /` |
| Panel | `/admin/` muestra **Entrar al demo**: abre sesión como vendedor, sin contraseña. Los visitantes no ven ajustes ni usuarios |
| Fotos subidas | Se ven en el panel pero no se publican en el sitio, y se borran en el reinicio |
| Contacto | Sin teléfono ni email; WhatsApp abre con el mensaje y sin destinatario, para no escribirle a nadie real |
| Créditos | `/demo/creditos` lista autor, licencia y fuente de cada foto |

## El paquete de datos

Vive en el repositorio [chichorivera/autto-demo](https://github.com/chichorivera/autto-demo): un `pack.json` con modelos, versiones, precios y sets de fotos, más las fotos en WebP. Un **set** son fotos del mismo auto físico, así el color publicado calza con todas sus fotos.

Las fotos vienen de [Wikimedia Commons](https://commons.wikimedia.org) (CC0, CC BY y CC BY-SA) y cada una se revisa a ojo antes de entrar al paquete. Su autoría y licencia viajan con ellas: en el `pack.json`, en la descripción de cada auto y en `/demo/creditos`.

`AUTTO_DEMO_PACK` o `-paquete` aceptan una carpeta o una URL `.tar.gz` para usar un paquete propio, por ejemplo con fotos de tu automotora.
