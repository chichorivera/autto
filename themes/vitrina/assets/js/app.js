// Componentes Alpine del theme Vitrina. Se cargan antes que Alpine (defer en orden).

/** Galería de la ficha: navegación, lightbox y gestos táctiles. */
window.gallery = (n) => ({
  i: 0,
  n,
  open: false,
  startX: 0,
  next() { this.i = (this.i + 1) % this.n; },
  prev() { this.i = (this.i - 1 + this.n) % this.n; },
  touchStart(e) { this.startX = e.changedTouches[0].clientX; },
  touchEnd(e) {
    const dx = e.changedTouches[0].clientX - this.startX;
    if (Math.abs(dx) > 40) dx < 0 ? this.next() : this.prev();
  },
  init() {
    this.$watch("open", (v) => { document.documentElement.style.overflow = v ? "hidden" : ""; });
  },
});

/** Compartir con la hoja nativa del sistema o, si no existe, copiar el enlace. */
window.share = async (url, title) => {
  if (navigator.share) {
    try { await navigator.share({ url, title }); } catch { /* cancelado por el usuario */ }
    return;
  }
  await navigator.clipboard.writeText(url);
  alert("Enlace copiado");
};
