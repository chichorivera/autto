# 0004 · CSRF con `CrossOriginProtection` y sin confiar en `X-Forwarded-For`

- **Estado:** aceptada
- **Fecha:** 2026-11

## Contexto

El panel usa una cookie de sesión, así que necesita protección CSRF. Los tokens sincronizados agregan estado y complejidad al cliente. Por otro lado, el límite de intentos de login necesita la IP del cliente, y el middleware `RealIP` de chi la toma de `X-Forwarded-For` sin verificar quién envía esa cabecera.

## Decisión

- CSRF con `http.NewCrossOriginProtection` (Go ≥ 1.25), que rechaza peticiones mutantes de otro origen usando `Sec-Fetch-Site` y `Origin`. Se suma a la cookie `SameSite=Lax`.
- No se usa `RealIP`: la IP del cliente es `RemoteAddr`.

## Consecuencias

- No hay tokens CSRF en formularios ni en la API; los scripts deben enviar `Origin`.
- Detrás de un proxy, todos los logins comparten la IP del proxy para el límite de intentos. Un atacante no puede saltarse el límite falsificando cabeceras. Si hace falta, se agregará una opción explícita de proxies de confianza.
