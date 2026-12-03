# 0006 · Fotos como variantes WebP sin agrandar

- **Estado:** aceptada
- **Fecha:** 2026-11

## Contexto

Las fotos son lo más pesado del sitio y lo que más vende. Llegan desde celulares: de 3 a 12 MB, rotadas por EXIF, a veces en PNG.

## Decisión

- Al subir, se aplica la orientación EXIF y se generan variantes WebP de 400, 800 y 1600 px (calidad 78) con remuestreo Catmull-Rom.
- Una imagen más chica que una variante **no se agranda**: se guarda a su tamaño real y `srcset` declara ese ancho real.
- Los originales no se guardan.
- Las claves son aleatorias y se sirven con caché inmutable.

## Consecuencias

- Una foto típica pesa entre 60 y 150 KB en la ficha, en lugar de varios MB.
- Sin originales no se pueden regenerar variantes de mayor tamaño. Se acepta a cambio de menos disco; si hiciera falta, se agregará una opción para conservarlos.
- HEIC no está soportado (no hay decodificador en Go puro): el error pide subir JPG, PNG o WebP.
