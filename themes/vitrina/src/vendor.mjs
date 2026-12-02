// Copia dependencias de terceros a assets/ para servirlas desde el propio
// sitio (sin CDNs externos: mejor rendimiento, privacidad y funcionamiento offline).
import { copyFileSync, mkdirSync } from "node:fs";

const files = [
  ["node_modules/alpinejs/dist/cdn.min.js", "assets/js/alpine.min.js"],
  ["node_modules/@alpinejs/collapse/dist/cdn.min.js", "assets/js/alpine-collapse.min.js"],
  ["node_modules/@fontsource-variable/archivo/files/archivo-latin-wdth-normal.woff2", "assets/fonts/archivo-latin-wdth.woff2"],
];

for (const [from, to] of files) {
  mkdirSync(to.substring(0, to.lastIndexOf("/")), { recursive: true });
  copyFileSync(from, to);
  console.log(`copiado ${to}`);
}
