import { useQueryClient } from "@tanstack/react-query";
import { Car, ExternalLink, LogOut, Menu, Settings, Users, X } from "lucide-react";
import { useEffect, useState } from "react";
import { NavLink, Navigate, Outlet, useLocation, useNavigate } from "react-router";
import { api } from "@/lib/api";
import { applyBrand, useMe, useSetupNeeded } from "@/lib/session";
import { cn } from "@/lib/utils";

const nav = [
  { to: "/vehiculos", label: "Vehículos", icon: Car, adminOnly: false },
  { to: "/ajustes", label: "Ajustes del sitio", icon: Settings, adminOnly: true },
  { to: "/usuarios", label: "Usuarios", icon: Users, adminOnly: true },
];

/** Atajos globales: "n" crea un vehículo, "/" enfoca la búsqueda. */
function useShortcuts() {
  const navigate = useNavigate();
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const t = e.target as HTMLElement;
      if (e.metaKey || e.ctrlKey || e.altKey || t.closest("input, textarea, select, [contenteditable]")) return;
      if (e.key === "n") {
        e.preventDefault();
        navigate("/vehiculos/nuevo");
      } else if (e.key === "/") {
        const search = document.querySelector<HTMLInputElement>("[data-search]");
        if (search) {
          e.preventDefault();
          search.focus();
        }
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [navigate]);
}

export function AppShell() {
  const me = useMe();
  const setup = useSetupNeeded();
  const location = useLocation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  // El menú móvil queda abierto solo en la ruta donde se abrió: navegar lo cierra.
  const [menuPath, setMenuPath] = useState<string | null>(null);
  const menuOpen = menuPath === location.pathname;
  const setMenuOpen = (open: boolean) => setMenuPath(open ? location.pathname : null);
  useShortcuts();

  useEffect(() => applyBrand(me.data?.site.brandColor), [me.data?.site.brandColor]);

  if (setup.data) return <Navigate to="/setup" replace />;
  if (me.isLoading || setup.isLoading) return null;
  if (!me.data) return <Navigate to="/login" replace state={{ from: location.pathname }} />;

  const { user, site } = me.data;
  const isAdmin = user.role === "admin";

  async function logout() {
    await api.del("/admin/session");
    qc.setQueryData(["me"], null);
    navigate("/login", { replace: true });
  }

  const sidebar = (
    <div className="flex h-full flex-col">
      <div className="flex h-14 items-center gap-2.5 px-4">
        <span className="grid size-7 place-items-center rounded-md bg-brand text-xs font-extrabold text-white wide">
          {site.name.trim().charAt(0).toUpperCase()}
        </span>
        <span className="truncate font-bold">{site.name}</span>
      </div>
      <nav className="flex-1 space-y-0.5 px-2 py-3" aria-label="Panel">
        {nav.filter((n) => isAdmin || !n.adminOnly).map(({ to, label, icon: Icon }) => (
          <NavLink
            key={to}
            to={to}
            className={({ isActive }) =>
              cn(
                "flex h-9 items-center gap-2.5 rounded-md px-2.5 font-medium text-ink-soft transition-colors hover:bg-sunken hover:text-ink",
                isActive && "bg-surface text-ink shadow-[0_0_0_1px_var(--line)]",
              )
            }
          >
            <Icon className="size-4" aria-hidden />
            {label}
          </NavLink>
        ))}
      </nav>
      <div className="space-y-0.5 border-t border-line p-2">
        <a href="/" target="_blank" rel="noopener" className="flex h-9 items-center gap-2.5 rounded-md px-2.5 text-ink-soft hover:bg-sunken hover:text-ink">
          <ExternalLink className="size-4" aria-hidden /> Ver sitio
        </a>
        <button type="button" onClick={logout} className="flex h-9 w-full items-center gap-2.5 rounded-md px-2.5 text-ink-soft hover:bg-sunken hover:text-ink">
          <LogOut className="size-4" aria-hidden /> Cerrar sesión
        </button>
        <p className="truncate px-2.5 pt-2 text-xs text-muted">{user.name} · {user.role === "admin" ? "Administrador" : "Vendedor"}</p>
      </div>
    </div>
  );

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[15rem_1fr]">
      <aside className="sticky top-0 hidden h-dvh border-r border-line bg-paper lg:block">{sidebar}</aside>

      <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-line bg-paper/90 px-4 backdrop-blur lg:hidden">
        <span className="font-bold">{site.name}</span>
        <button type="button" onClick={() => setMenuOpen(true)} className="grid size-9 place-items-center rounded-md hover:bg-sunken" aria-label="Abrir menú">
          <Menu className="size-5" />
        </button>
      </header>
      {menuOpen && (
        <div className="fixed inset-0 z-30 lg:hidden" role="dialog" aria-modal="true" aria-label="Menú">
          <div className="absolute inset-0 bg-black/40" onClick={() => setMenuOpen(false)} />
          <div className="absolute inset-y-0 left-0 w-64 bg-paper shadow-xl">
            <button type="button" onClick={() => setMenuOpen(false)} className="absolute top-3 right-3 grid size-9 place-items-center rounded-md hover:bg-sunken" aria-label="Cerrar menú">
              <X className="size-5" />
            </button>
            {sidebar}
          </div>
        </div>
      )}

      <main className="min-w-0 bg-surface/40 px-4 py-6 sm:px-8 sm:py-8 lg:border-l-0">
        <div className="mx-auto max-w-6xl">
          {me.data.demo && <DemoNotice nextReset={me.data.demo.nextReset} />}
          <Outlet />
        </div>
      </main>
    </div>
  );
}

/** Aviso permanente del modo demo dentro del panel. */
function DemoNotice({ nextReset }: { nextReset: string }) {
  const at = new Date(nextReset);
  const time = Number.isNaN(at.getTime()) || at.getFullYear() < 2000
    ? null
    : at.toLocaleTimeString("es-CL", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
  return (
    <p className="mb-6 flex flex-wrap items-center gap-x-2 gap-y-1 rounded-lg border border-line bg-paper px-4 py-3 text-sm text-ink-soft">
      <span className="rounded-sm bg-brand px-1.5 py-0.5 text-[0.6875rem] font-bold uppercase tracking-wide text-white">Demo</span>
      Explora con confianza: los datos vuelven a su estado inicial{time ? ` a las ${time}` : " cada hora"}. Las fotos que subas no se publican en el sitio.
    </p>
  );
}
