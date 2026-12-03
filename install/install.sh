#!/bin/sh
# Instalador de Autto para servidores Linux con systemd.
#
#   curl -fsSL https://raw.githubusercontent.com/chichorivera/autto/main/install/install.sh | sh
#
# Variables opcionales (para instalaciones sin preguntas):
#   AUTTO_DOMAIN=autos.midominio.cl   dominio; activa HTTPS automático
#   AUTTO_ACME_EMAIL=yo@midominio.cl  contacto para Let's Encrypt
#   AUTTO_VERSION=v0.1.0              versión a instalar (por defecto, la última)
#
# Qué hace: descarga el binario de GitHub Releases verificando su checksum,
# crea el usuario de sistema `autto`, el directorio /var/lib/autto y un
# servicio systemd, y arranca el sitio. Se puede ejecutar de nuevo para actualizar.

set -eu

REPO="chichorivera/autto"
INSTALL_BIN="/usr/local/bin/autto"
DATA_DIR="/var/lib/autto"
SERVICE="/etc/systemd/system/autto.service"

# --- utilidades ------------------------------------------------------------

bold() { printf '\033[1m%s\033[0m\n' "$*"; }
info() { printf '  %s\n' "$*"; }
fail() { printf '\033[31merror:\033[0m %s\n' "$*" >&2; exit 1; }

need() { command -v "$1" >/dev/null 2>&1 || fail "falta el comando '$1'. Instálalo y vuelve a intentar."; }

# Ejecuta como root, usando sudo si hace falta.
as_root() {
  if [ "$(id -u)" -eq 0 ]; then "$@"; else sudo "$@"; fi
}

# Lee una respuesta desde la terminal aunque el script llegue por una tubería.
ask() {
  prompt=$1 default=$2
  if [ -r /dev/tty ]; then
    printf '%s ' "$prompt" >/dev/tty
    read -r answer </dev/tty || answer=""
  else
    answer=""
  fi
  [ -n "$answer" ] && printf '%s' "$answer" || printf '%s' "$default"
}

# --- comprobaciones ---------------------------------------------------------

[ "$(uname -s)" = "Linux" ] || fail "este instalador es para Linux. En macOS usa: brew install go && make build, o Docker."
need curl
need tar
need systemctl
command -v sha256sum >/dev/null 2>&1 || need shasum
if [ "$(id -u)" -ne 0 ]; then need sudo; fi

case "$(uname -m)" in
  x86_64 | amd64) ARCH=amd64 ;;
  aarch64 | arm64) ARCH=arm64 ;;
  *) fail "arquitectura no soportada: $(uname -m)" ;;
esac

bold "Autto · instalador"

# --- descarga y verificación ------------------------------------------------

VERSION=${AUTTO_VERSION:-latest}
if [ "$VERSION" = "latest" ]; then
  BASE="https://github.com/$REPO/releases/latest/download"
else
  BASE="https://github.com/$REPO/releases/download/$VERSION"
fi
ARCHIVE="autto_linux_${ARCH}.tar.gz"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM

info "Descargando $ARCHIVE ($VERSION)…"
curl -fsSL "$BASE/$ARCHIVE" -o "$TMP/$ARCHIVE" || fail "no se pudo descargar $BASE/$ARCHIVE"
curl -fsSL "$BASE/checksums.txt" -o "$TMP/checksums.txt" || fail "no se pudo descargar checksums.txt"

info "Verificando checksum…"
EXPECTED=$(grep " $ARCHIVE\$" "$TMP/checksums.txt" | cut -d' ' -f1)
[ -n "$EXPECTED" ] || fail "$ARCHIVE no aparece en checksums.txt"
if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL=$(sha256sum "$TMP/$ARCHIVE" | cut -d' ' -f1)
else
  ACTUAL=$(shasum -a 256 "$TMP/$ARCHIVE" | cut -d' ' -f1)
fi
[ "$EXPECTED" = "$ACTUAL" ] || fail "el checksum no coincide: el archivo está corrupto o fue alterado"

tar -xzf "$TMP/$ARCHIVE" -C "$TMP" autto
as_root install -m 0755 "$TMP/autto" "$INSTALL_BIN"
info "Instalado $("$INSTALL_BIN" version)"

# --- usuario, datos y configuración -----------------------------------------

if ! id autto >/dev/null 2>&1; then
  as_root useradd --system --home-dir "$DATA_DIR" --shell /usr/sbin/nologin autto
fi
as_root mkdir -p "$DATA_DIR"
as_root chown autto:autto "$DATA_DIR"
as_root chmod 0750 "$DATA_DIR"

ENV_FILE="$DATA_DIR/autto.env"
if [ ! -f "$ENV_FILE" ]; then
  DOMAIN=${AUTTO_DOMAIN:-}
  if [ -z "$DOMAIN" ]; then
    DOMAIN=$(ask "¿Dominio del sitio? (ej. autos.midominio.cl, Enter para usar la IP):" "")
  fi
  EMAIL=${AUTTO_ACME_EMAIL:-}
  if [ -n "$DOMAIN" ] && [ -z "$EMAIL" ]; then
    EMAIL=$(ask "¿Email para avisos del certificado HTTPS? (opcional):" "")
  fi

  {
    echo "# Configuración de Autto. Reinicia con: sudo systemctl restart autto"
    echo "AUTTO_DATA_DIR=$DATA_DIR"
    if [ -n "$DOMAIN" ]; then
      echo "AUTTO_DOMAIN=$DOMAIN"
      [ -n "$EMAIL" ] && echo "AUTTO_ACME_EMAIL=$EMAIL"
    else
      echo "AUTTO_ADDR=:80"
    fi
  } > "$TMP/autto.env"
  as_root install -o autto -g autto -m 0640 "$TMP/autto.env" "$ENV_FILE"
else
  info "Se mantiene la configuración existente en $ENV_FILE"
  DOMAIN=$(as_root sed -n 's/^AUTTO_DOMAIN=//p' "$ENV_FILE")
fi

# --- servicio systemd --------------------------------------------------------

cat > "$TMP/autto.service" <<EOF
[Unit]
Description=Autto: sitio web de la automotora
After=network-online.target
Wants=network-online.target

[Service]
User=autto
Group=autto
EnvironmentFile=$ENV_FILE
ExecStart=$INSTALL_BIN serve
Restart=on-failure
RestartSec=3
# Permite abrir los puertos 80/443 sin ser root.
AmbientCapabilities=CAP_NET_BIND_SERVICE
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=$DATA_DIR

[Install]
WantedBy=multi-user.target
EOF
as_root install -m 0644 "$TMP/autto.service" "$SERVICE"
as_root systemctl daemon-reload
as_root systemctl enable --now autto >/dev/null 2>&1
as_root systemctl restart autto

# --- resultado ---------------------------------------------------------------

sleep 2
if ! as_root systemctl is-active --quiet autto; then
  fail "el servicio no arrancó. Revisa: sudo journalctl -u autto -n 50"
fi

if [ -n "$DOMAIN" ]; then
  URL="https://$DOMAIN"
else
  IP=$(curl -fsS --max-time 3 https://api.ipify.org 2>/dev/null || hostname -I 2>/dev/null | cut -d' ' -f1)
  URL="http://${IP:-localhost}"
fi

echo
bold "Autto está corriendo."
info "Completa la configuración en: $URL/admin/"
[ -n "$DOMAIN" ] && info "El certificado HTTPS se emite en el primer acceso (el DNS de $DOMAIN debe apuntar a este servidor)."
info "Logs:       sudo journalctl -u autto -f"
info "Datos:      $DATA_DIR (respáldalo completo)"
