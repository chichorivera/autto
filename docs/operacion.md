# Operación

Cómo instalar, configurar, respaldar y actualizar un sitio Autto.

## Requisitos del servidor

- Linux x86-64 o ARM64 con systemd (Ubuntu 22.04+, Debian 12+ y equivalentes).
- 512 MB de RAM y 1 vCPU bastan para un sitio con cientos de autos.
- Puertos 80 y 443 abiertos.
- Para HTTPS, un dominio cuyo registro DNS **A/AAAA** apunte al servidor.

## Instalar

```bash
curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | sh
```

Sin preguntas (útil en scripts o cloud-init):

```bash
curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | AUTTO_DOMAIN=autos.midominio.cl AUTTO_ACME_EMAIL=yo@midominio.cl sh
```

Luego abre `https://autos.midominio.cl/admin/` y completa el asistente.

### Docker

```bash
docker run -d --name autto -p 80:80 -p 443:443 \
  -e AUTTO_DOMAIN=autos.midominio.cl -v autto:/data ghcr.io/chichorivera/autto
```

O con el `compose.yml` del repositorio: `AUTTO_DOMAIN=autos.midominio.cl docker compose up -d`.

## Configuración

Por variables de entorno o en `/var/lib/autto/autto.env` (formato `CLAVE=valor`). Tras editar el archivo, ejecuta `sudo systemctl restart autto`.

| Variable | Por defecto | Descripción |
|---|---|---|
| `AUTTO_DATA_DIR` | `./data` | Directorio de datos |
| `AUTTO_DOMAIN` | — | Dominio. Activa HTTPS automático (Let's Encrypt) en 80/443 |
| `AUTTO_ACME_EMAIL` | — | Email para avisos de vencimiento del certificado |
| `AUTTO_ADDR` | `:8080` | Dirección HTTP cuando no hay dominio |
| `AUTTO_BASE_URL` | derivada | URL pública si hay un proxy delante (p. ej. `https://autos.cl`) |
| `AUTTO_SECURE_COOKIES` | `true` con dominio | Fuerza cookies `Secure` (actívalo detrás de un proxy HTTPS) |
| `AUTTO_CLIENT_IP_HEADER` | — | Cabecera con la IP real del visitante que fija tu proxy (`X-Real-IP`, `CF-Connecting-IP`). Solo detrás de un proxy de confianza |
| `AUTTO_DEV` | `false` | Modo desarrollo: recarga de templates y logs detallados |
| `AUTTO_DEMO` | — | Modo demo público: `minimo` o `amplio`. Ver [Demo](demo.md) |
| `AUTTO_DEMO_PACK` | paquete oficial | Carpeta o URL `.tar.gz` del paquete de demo |
| `AUTTO_DEMO_RESET` | `1h` | Cada cuánto vuelve el demo a su estado inicial |

### Detrás de un proxy (Nginx, Caddy, Cloudflare Tunnel)

No definas `AUTTO_DOMAIN`. Usa `AUTTO_ADDR=127.0.0.1:8080`, `AUTTO_BASE_URL=https://tu-dominio` y `AUTTO_SECURE_COOKIES=true`, y apunta el proxy a ese puerto.

El límite de intentos de login se aplica por IP. Por defecto Autto no confía en ninguna cabecera (se podría falsificar), así que detrás de un proxy todos los visitantes comparten la IP del proxy. Si tu proxy fija la IP real en una cabecera y **sobrescribe** la que envíe el cliente, indícala con `AUTTO_CLIENT_IP_HEADER` (por ejemplo `X-Real-IP` en Nginx o Railway, `CF-Connecting-IP` en Cloudflare). No la actives si Autto también es accesible sin pasar por el proxy.

### En Railway

Railway construye el `Dockerfile` del repositorio y pone HTTPS con tu dominio.

1. Crea un servicio desde el repositorio (o con `railway up` desde una copia local).
2. Agrega un volumen montado en `/data`.
3. Variables: `RUNTIME_IMAGE=alpine:3.22` (Railway no ejecuta la base distroless por defecto), `AUTTO_BASE_URL=https://tu-dominio`, `AUTTO_SECURE_COOKIES=true`, `AUTTO_CLIENT_IP_HEADER=X-Real-IP` y `PORT=8080`. No definas `AUTTO_DOMAIN`: el certificado lo gestiona Railway.
4. En *Settings → Networking* agrega tu dominio con el puerto 8080 y crea en tu DNS el `CNAME` (y el `TXT` de verificación) que te indique Railway.

Con 1 GB de volumen y el consumo típico (≈100 MB de RAM), cabe en el plan Hobby.

## Datos y respaldos

Todo vive en un directorio:

```
/var/lib/autto/
├── autto.db        # base de datos (SQLite, modo WAL)
├── autto.db-wal    # cambios recientes aún no consolidados
├── storage/        # fotos
├── themes/         # themes instalados
├── certs/          # certificados HTTPS
└── autto.env       # configuración
```

Respaldo consistente en caliente:

```bash
sudo sqlite3 /var/lib/autto/autto.db ".backup '/root/autto-$(date +%F).db'"
sudo tar czf /root/autto-storage-$(date +%F).tgz -C /var/lib/autto storage themes autto.env
```

Si prefieres copiar el directorio completo, detén el servicio antes (`sudo systemctl stop autto`) para que el `.db-wal` quede consolidado. Los respaldos desde el panel (`autto backup`) llegan en v0.2.

## Actualizar

Vuelve a ejecutar el instalador: conserva la configuración y los datos, reemplaza el binario y reinicia. Las migraciones de la base se aplican solas al arrancar.

```bash
curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | sh
# o una versión específica:
curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | AUTTO_VERSION=v0.1.1 sh
```

## Tareas comunes

| Necesito… | Comando |
|---|---|
| Ver logs | `sudo journalctl -u autto -f` |
| Reiniciar | `sudo systemctl restart autto` |
| Crear un usuario | `sudo -u autto env $(cat /var/lib/autto/autto.env) autto user create -email ana@autos.cl -name Ana -role vendedor` |
| Recuperar una contraseña | `sudo -u autto env $(cat /var/lib/autto/autto.env) autto user password -email ana@autos.cl` (cierra sus sesiones) |
| Cargar la automotora de ejemplo | `autto demo -perfil minimo` (reemplaza todos los autos) |
| Ver la versión | `autto version` |
| Comprobar que responde | `curl -fsS http://localhost/healthz` |

## Problemas frecuentes

| Síntoma | Causa probable | Solución |
|---|---|---|
| `bind: address already in use` | Otro proceso usa el puerto (Nginx, Apache u otra instancia) | `sudo ss -ltnp \| grep -E ':80\|:443'`; detén el otro servicio o usa `AUTTO_ADDR` |
| El certificado no se emite | El DNS aún no apunta al servidor o el puerto 80 está cerrado | `dig +short tu-dominio`; abre 80/443 en el firewall del proveedor |
| Las fotos no suben | Archivo de más de 25 MB o formato HEIC | Exporta como JPG desde el teléfono (en iPhone: Ajustes → Cámara → Formatos → Más compatible) |
| «Demasiados intentos» al entrar | 10 logins fallidos en un minuto desde la misma IP | Espera un minuto |
