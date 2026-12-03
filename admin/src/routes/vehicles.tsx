import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Copy, ImageOff, MoreHorizontal, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/field";
import { ConfirmDialog, EmptyState, PageHeader, Skeleton, StatusBadge } from "@/components/ui/misc";
import { ApiError, type Page, type Status, type Vehicle, api, photoURL } from "@/lib/api";
import { cn, km, money, plural, timeAgo } from "@/lib/utils";

const tabs: { value: Status | ""; label: string }[] = [
  { value: "", label: "Todos" },
  { value: "disponible", label: "Disponibles" },
  { value: "reservado", label: "Reservados" },
  { value: "borrador", label: "Borradores" },
  { value: "vendido", label: "Vendidos" },
];

export function VehiclesPage() {
  const [params, setParams] = useSearchParams();
  const status = params.get("estado") ?? "";
  const page = Number(params.get("pagina") ?? 1);
  const [query, setQuery] = useState(params.get("q") ?? "");
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [toDelete, setToDelete] = useState<Vehicle | null>(null);

  // La búsqueda se aplica 250 ms después de dejar de escribir.
  useEffect(() => {
    const t = setTimeout(() => {
      setParams((p) => {
        if (query) p.set("q", query);
        else p.delete("q");
        p.delete("pagina");
        return p;
      }, { replace: true });
    }, 250);
    return () => clearTimeout(t);
  }, [query, setParams]);

  const qs = new URLSearchParams();
  if (status) qs.set("estado", status);
  const q = params.get("q");
  if (q) qs.set("q", q);
  if (page > 1) qs.set("pagina", String(page));

  const list = useQuery({
    queryKey: ["vehicles", qs.toString()],
    queryFn: () => api.get<Page<Vehicle>>(`/admin/vehicles?${qs}`),
    placeholderData: keepPreviousData,
  });
  const stats = useQuery({
    queryKey: ["stats"],
    queryFn: () => api.get<{ byStatus: Record<Status, number> }>("/admin/stats"),
  });

  const duplicate = useMutation({
    mutationFn: (id: number) => api.post<Vehicle>(`/admin/vehicles/${id}/duplicate`),
    onSuccess: (v) => {
      qc.invalidateQueries({ queryKey: ["vehicles"] });
      toast.success("Vehículo duplicado como borrador. Agrega las fotos y publícalo.");
      navigate(`/vehiculos/${v.id}`);
    },
    onError: (e) => toast.error(e instanceof ApiError ? e.message : "No se pudo duplicar"),
  });
  const remove = useMutation({
    mutationFn: (id: number) => api.del(`/admin/vehicles/${id}`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["vehicles"] });
      qc.invalidateQueries({ queryKey: ["stats"] });
      toast.success("Vehículo eliminado");
      setToDelete(null);
    },
    onError: (e) => toast.error(e instanceof ApiError ? e.message : "No se pudo eliminar"),
  });

  const counts = stats.data?.byStatus;
  const total = counts ? Object.values(counts).reduce((a, b) => a + b, 0) : undefined;

  return (
    <>
      <PageHeader
        title="Vehículos"
        description={counts ? [plural(counts.disponible, "disponible", "disponibles"), plural(counts.reservado, "reservado", "reservados"), plural(counts.borrador, "borrador", "borradores")].join(", ") : " "}
        actions={
          <Button onClick={() => navigate("/vehiculos/nuevo")} title="Atajo: N">
            <Plus className="size-4" /> Nuevo vehículo
          </Button>
        }
      />

      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div role="tablist" aria-label="Filtrar por estado" className="flex gap-1 overflow-x-auto rounded-lg bg-sunken p-1">
          {tabs.map((t) => {
            const n = t.value ? counts?.[t.value] : total;
            const active = status === t.value;
            return (
              <button
                key={t.value}
                role="tab"
                aria-selected={active}
                onClick={() => setParams((p) => {
                  if (t.value) p.set("estado", t.value);
                  else p.delete("estado");
                  p.delete("pagina");
                  return p;
                })}
                className={cn(
                  "flex h-8 items-center gap-1.5 rounded-md px-3 font-medium whitespace-nowrap text-ink-soft transition-colors hover:text-ink",
                  active && "bg-surface text-ink shadow-sm",
                )}
              >
                {t.label}
                {n !== undefined && <span className="tabular text-xs text-muted">{n}</span>}
              </button>
            );
          })}
        </div>
        <div className="relative w-full sm:w-72">
          <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted" aria-hidden />
          <Input data-search value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Buscar marca, modelo, patente…" className="pl-9" aria-label="Buscar vehículos" />
          <kbd className="pointer-events-none absolute top-1/2 right-2.5 hidden -translate-y-1/2 rounded border sm:block border-line px-1.5 text-[0.7rem] text-muted">/</kbd>
        </div>
      </div>

      {list.isLoading ? (
        <div className="space-y-2">{Array.from({ length: 5 }, (_, i) => <Skeleton key={i} className="h-16" />)}</div>
      ) : list.error ? (
        <EmptyState title="No se pudo cargar el listado">{(list.error as Error).message}</EmptyState>
      ) : list.data && list.data.items.length === 0 ? (
        total === 0 ? (
          <EmptyState title="Publica tu primer auto" action={<Button onClick={() => navigate("/vehiculos/nuevo")}><Plus className="size-4" /> Nuevo vehículo</Button>}>
            Completa los datos, sube las fotos y queda visible en tu sitio al marcarlo como disponible.
          </EmptyState>
        ) : (
          <EmptyState title="Sin resultados">Prueba con otro estado o búsqueda.</EmptyState>
        )
      ) : (
        <div className={cn("overflow-hidden rounded-lg border border-line bg-surface transition-opacity", list.isPlaceholderData && "opacity-60")}>
          <table className="w-full">
            <thead className="border-b border-line bg-paper text-left text-xs text-muted">
              <tr>
                <th className="w-full py-2.5 pl-4 font-semibold">Vehículo</th>
                <th className="hidden py-2.5 font-semibold md:table-cell">Precio</th>
                <th className="hidden py-2.5 font-semibold lg:table-cell">Km</th>
                <th className="px-3 py-2.5 font-semibold">Estado</th>
                <th className="hidden py-2.5 font-semibold xl:table-cell">Actualizado</th>
                <th className="py-2.5 pr-4"><span className="sr-only">Acciones</span></th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {list.data?.items.map((v) => (
                <tr key={v.id} className="group hover:bg-paper/60">
                  {/* w-full + max-w-0: la celda absorbe el espacio y trunca en vez de ensanchar la tabla. */}
                  <td className="w-full max-w-0 py-2.5 pl-4">
                    <Link to={`/vehiculos/${v.id}`} className="flex items-center gap-3">
                      <div className="grid h-10 w-14 shrink-0 place-items-center overflow-hidden rounded-md bg-sunken sm:h-12 sm:w-16">
                        {v.photos[0] ? <img src={photoURL(v.photos[0])} alt="" className="size-full object-cover" loading="lazy" /> : <ImageOff className="size-4 text-muted" aria-label="Sin fotos" />}
                      </div>
                      <div className="min-w-0">
                        <p className="truncate font-semibold group-hover:underline">{v.brandName} {v.modelName} <span className="font-normal text-muted">{v.year}</span></p>
                        <p className="truncate text-xs text-muted">{v.version || "Sin versión"}{v.featured && " · Destacado"}</p>
                        <p className="tabular text-xs font-semibold md:hidden">{money(v.price)}</p>
                      </div>
                    </Link>
                  </td>
                  <td className="hidden whitespace-nowrap tabular font-semibold md:table-cell">{money(v.price)}</td>
                  <td className="hidden whitespace-nowrap tabular text-ink-soft lg:table-cell">{km(v.km)}</td>
                  <td className="px-3"><StatusBadge status={v.status} /></td>
                  <td className="hidden whitespace-nowrap text-muted xl:table-cell">{timeAgo(v.updatedAt)}</td>
                  <td className="pr-4 text-right">
                    <RowMenu
                      onEdit={() => navigate(`/vehiculos/${v.id}`)}
                      onDuplicate={() => duplicate.mutate(v.id)}
                      onDelete={() => setToDelete(v)}
                    />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {list.data && list.data.totalPages > 1 && (
            <div className="flex items-center justify-between border-t border-line px-4 py-3 text-muted">
              <span className="tabular">Página {list.data.page} de {list.data.totalPages}</span>
              <div className="flex gap-2">
                <Button variant="secondary" size="sm" disabled={page <= 1} onClick={() => setParams((p) => { p.set("pagina", String(page - 1)); return p; })}>Anterior</Button>
                <Button variant="secondary" size="sm" disabled={page >= list.data.totalPages} onClick={() => setParams((p) => { p.set("pagina", String(page + 1)); return p; })}>Siguiente</Button>
              </div>
            </div>
          )}
        </div>
      )}

      <ConfirmDialog
        open={toDelete !== null}
        title="¿Eliminar este vehículo?"
        confirmLabel="Eliminar"
        danger
        loading={remove.isPending}
        onCancel={() => setToDelete(null)}
        onConfirm={() => toDelete && remove.mutate(toDelete.id)}
      >
        Se borrarán <strong>{toDelete?.brandName} {toDelete?.modelName} {toDelete?.year}</strong> y sus fotos. Si ya se vendió, márcalo como vendido en vez de eliminarlo: así su URL sigue funcionando.
      </ConfirmDialog>
    </>
  );
}

function RowMenu({ onEdit, onDuplicate, onDelete }: { onEdit: () => void; onDuplicate: () => void; onDelete: () => void }) {
  const [open, setOpen] = useState(false);
  useEffect(() => {
    if (!open) return;
    const close = () => setOpen(false);
    window.addEventListener("click", close);
    return () => window.removeEventListener("click", close);
  }, [open]);

  const item = "flex w-full items-center gap-2 rounded px-2.5 py-1.5 text-left hover:bg-sunken";
  return (
    <div className="relative inline-block">
      <Button variant="ghost" size="icon" aria-label="Acciones" aria-expanded={open} onClick={(e) => { e.stopPropagation(); setOpen(!open); }}>
        <MoreHorizontal className="size-4" />
      </Button>
      {open && (
        <div role="menu" className="absolute right-0 z-10 mt-1 w-40 rounded-md border border-line bg-surface p-1 text-left shadow-lg">
          <button role="menuitem" className={item} onClick={onEdit}><Pencil className="size-3.5" /> Editar</button>
          <button role="menuitem" className={item} onClick={onDuplicate}><Copy className="size-3.5" /> Duplicar</button>
          <button role="menuitem" className={cn(item, "text-danger")} onClick={onDelete}><Trash2 className="size-3.5" /> Eliminar</button>
        </div>
      )}
    </div>
  );
}
