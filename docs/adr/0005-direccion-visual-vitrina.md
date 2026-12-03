# 0005 · Dirección visual del theme Vitrina

- **Estado:** aceptada
- **Fecha:** 2026-11

## Contexto

Los sitios de automotoras suelen verse iguales: plantillas genéricas, banners saturados y fichas que parecen planillas. Vitrina es la primera impresión del producto y debe funcionar con el color de marca de cualquier automotora.

## Decisión

- **Tipografía:** Archivo variable con eje de ancho (`wdth`). Las cifras y titulares van en ancho expandido (125 %), que evoca la gráfica automotriz; el texto corrido va en ancho normal. Es un solo archivo de 90 KB.
- **Color:** un único token `--brand` configurable. Las variantes se derivan con `color-mix()` y el texto sobre la marca se elige por luminancia para cumplir contraste AA. Los neutros son cálidos, no grises fríos.
- **Ficha como «tablero»:** precio, año, kilometraje y transmisión en un panel de cifras grandes, porque es lo que el comprador compara primero.
- **Móvil primero:** barra fija de WhatsApp en la ficha, filtros como hoja inferior y revisión a 360 px sin desborde.
- **Modo claro y oscuro** por ajuste del theme.

## Consecuencias

- Cualquier color de marca se ve bien sin que nadie toque el CSS.
- Los themes de terceros pueden reutilizar el mismo contrato (`--brand`, `brandVars`).
