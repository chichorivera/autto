import { useQuery } from "@tanstack/react-query";
import { ApiError, type Me, api } from "./api";

/** Sesión actual. `data` es null si no hay sesión (401). */
export function useMe() {
  return useQuery({
    queryKey: ["me"],
    queryFn: async (): Promise<Me | null> => {
      try {
        return await api.get<Me>("/admin/me");
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) return null;
        throw e;
      }
    },
    staleTime: 5 * 60_000,
  });
}

interface Install {
  needed: boolean;
  demo: boolean;
}

function installQuery<T>(select: (i: Install) => T) {
  return { queryKey: ["setup"], queryFn: () => api.get<Install>("/setup"), staleTime: Infinity, select };
}

/** Indica si la instalación aún no tiene usuarios (asistente /setup). */
export function useSetupNeeded() {
  return useQuery(installQuery((i) => i.needed));
}

/** Indica si el servidor corre en modo demo (acceso directo, datos ficticios). */
export function useDemoMode() {
  return useQuery(installQuery((i) => i.demo));
}

/** Aplica el color de marca del sitio al panel. */
export function applyBrand(hex: string | undefined) {
  if (hex && /^#[0-9a-f]{6}$/i.test(hex)) document.documentElement.style.setProperty("--brand", hex);
}
