import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, ExternalLink } from "lucide-react";
import { type FormEvent, useEffect, useEffectEvent, useState } from "react";
import { Link, useBlocker, useNavigate, useParams } from "react-router";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field, Input, Select, Switch, Textarea } from "@/components/ui/field";
import { Card, ConfirmDialog, Skeleton, StatusBadge } from "@/components/ui/misc";
import { EquipmentInput } from "@/features/vehicles/equipment-input";
import { PhotoManager } from "@/features/vehicles/photo-manager";
import { ApiError, type Brand, type Model, type Options, type Photo, type Vehicle, type VehicleInput, api } from "@/lib/api";
import { number, parseNumber } from "@/lib/utils";

const empty = (): VehicleInput => ({
  brandId: 0, modelId: 0, version: "", year: new Date().getFullYear() - 1, km: 0, price: 0, priceUf: null,
  fuel: "bencina", transmission: "automatica", body: "suv", drivetrain: "4x2", color: "", doors: 5,
  engineCc: 0, plate: "", plateVisibility: "oculta", description: "", equipment: [], status: "borrador", featured: false,
});

const toInput = (v: Vehicle): VehicleInput => ({
  brandId: v.brandId, modelId: v.modelId, version: v.version, year: v.year, km: v.km, price: v.price,
  priceUf: v.priceUf, fuel: v.fuel, transmission: v.transmission, body: v.body, drivetrain: v.drivetrain,
  color: v.color, doors: v.doors, engineCc: v.engineCc, plate: v.plate, plateVisibility: v.plateVisibility,
  description: v.description, equipment: v.equipment, status: v.status, featured: v.featured,
});

/** Carga el vehículo y monta el formulario. La `key` reinicia el estado al cambiar de vehículo. */
export function VehicleEditPage() {
  const { id } = useParams();
  const vehicleId = id ? Number(id) : null;
  const vehicle = useQuery({
    queryKey: ["vehicle", vehicleId],
    queryFn: () => api.get<Vehicle>(`/admin/vehicles/${vehicleId}`),
    enabled: vehicleId !== null,
  });

  if (vehicleId && vehicle.isLoading) {
    return <div className="space-y-4"><Skeleton className="h-10 w-72" /><Skeleton className="h-64" /><Skeleton className="h-96" /></div>;
  }
  if (vehicle.error) {
    return <p className="text-danger">No se pudo cargar el vehículo: {(vehicle.error as Error).message}</p>;
  }
  return <VehicleForm key={vehicleId ?? "nuevo"} vehicleId={vehicleId} vehicle={vehicle.data} />;
}

function VehicleForm({ vehicleId, vehicle: v }: { vehicleId: number | null; vehicle: Vehicle | undefined }) {
  const navigate = useNavigate();
  const qc = useQueryClient();

  const options = useQuery({ queryKey: ["options"], queryFn: () => api.get<Options>("/admin/options"), staleTime: Infinity });
  const brands = useQuery({ queryKey: ["brands"], queryFn: () => api.get<Brand[]>("/admin/brands"), staleTime: Infinity });

  const [form, setForm] = useState<VehicleInput>(() => (v ? toInput(v) : empty()));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [dirty, setDirty] = useState(false);
  const [pending, setPending] = useState<File[]>([]);
  const [photoToDelete, setPhotoToDelete] = useState<Photo | null>(null);

  const models = useQuery({
    queryKey: ["models", form.brandId],
    queryFn: () => api.get<Model[]>(`/admin/brands/${form.brandId}/models`),
    enabled: form.brandId > 0,
    staleTime: Infinity,
  });

  const set = <K extends keyof VehicleInput>(key: K, value: VehicleInput[K]) => {
    setForm((f) => ({ ...f, [key]: value, ...(key === "brandId" ? { modelId: 0 } : {}) }));
    setErrors((e) => ({ ...e, [key]: "" }));
    setDirty(true);
  };

  const upload = useMutation({
    mutationFn: async ({ id, files }: { id: number; files: File[] }) => {
      const fd = new FormData();
      files.forEach((f) => fd.append("files", f));
      return api.post<{ added: Photo[]; failed: { file: string; error: string }[] | null }>(`/admin/vehicles/${id}/photos`, fd);
    },
    onSuccess: (res, { id }) => {
      setPending([]);
      res.failed?.forEach((f) => toast.error(`${f.file}: ${f.error}`));
      qc.invalidateQueries({ queryKey: ["vehicle", id] });
      qc.invalidateQueries({ queryKey: ["vehicles"] });
    },
    onError: (e) => toast.error(e instanceof ApiError ? e.message : "No se pudieron subir las fotos"),
  });

  const save = useMutation({
    mutationFn: (input: VehicleInput) =>
      vehicleId ? api.put<Vehicle>(`/admin/vehicles/${vehicleId}`, input) : api.post<Vehicle>("/admin/vehicles", input),
    onSuccess: async (saved) => {
      setDirty(false);
      qc.setQueryData(["vehicle", saved.id], saved);
      qc.invalidateQueries({ queryKey: ["vehicles"] });
      qc.invalidateQueries({ queryKey: ["stats"] });
      if (pending.length) await upload.mutateAsync({ id: saved.id, files: pending });
      toast.success(vehicleId ? "Cambios guardados" : "Vehículo creado");
      if (!vehicleId) navigate(`/vehiculos/${saved.id}`, { replace: true });
    },
    onError: (e) => {
      if (e instanceof ApiError && Object.keys(e.fields).length) {
        setErrors(e.fields);
        toast.error(e.message);
        document.querySelector("[aria-invalid=true]")?.scrollIntoView({ behavior: "smooth", block: "center" });
      } else {
        toast.error(e instanceof ApiError ? e.message : "No se pudo guardar");
      }
    },
  });

  const reorder = useMutation({
    mutationFn: (ids: number[]) => api.put(`/admin/vehicles/${vehicleId}/photos/order`, { ids }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["vehicle", vehicleId] }),
    onError: () => toast.error("No se pudo guardar el orden de las fotos"),
  });
  const deletePhoto = useMutation({
    mutationFn: (p: Photo) => api.del(`/admin/vehicles/${vehicleId}/photos/${p.id}`),
    onSuccess: () => {
      setPhotoToDelete(null);
      qc.invalidateQueries({ queryKey: ["vehicle", vehicleId] });
    },
    onError: () => toast.error("No se pudo eliminar la foto"),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate(form);
  }

  // ⌘/Ctrl+S guarda. useEffectEvent lee siempre el formulario vigente sin re-suscribir.
  const onSaveShortcut = useEffectEvent((e: KeyboardEvent) => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "s") {
      e.preventDefault();
      save.mutate(form);
    }
  });
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => onSaveShortcut(e);
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  // Aviso al salir con cambios sin guardar.
  const hasChanges = dirty || pending.length > 0;
  const blocker = useBlocker(({ currentLocation, nextLocation }) => hasChanges && !save.isPending && currentLocation.pathname !== nextLocation.pathname);
  useEffect(() => {
    if (!hasChanges) return;
    const onUnload = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", onUnload);
    return () => window.removeEventListener("beforeunload", onUnload);
  }, [hasChanges]);

  function addPhotos(files: File[]) {
    if (vehicleId) upload.mutate({ id: vehicleId, files });
    else {
      setPending((p) => [...p, ...files]);
    }
  }

  const o = options.data;
  const title = v ? `${v.brandName} ${v.modelName} ${v.year}` : "Nuevo vehículo";
  const brandOptions = (brands.data ?? []).map((b) => ({ value: String(b.id), label: b.name }));
  const modelOptions = (models.data ?? []).map((m) => ({ value: String(m.id), label: m.name }));
  const err = (k: string) => errors[k] || undefined;

  return (
    <form onSubmit={onSubmit} noValidate>
      <Link to="/vehiculos" className="mb-3 inline-flex items-center gap-1.5 text-muted hover:text-ink">
        <ArrowLeft className="size-4" /> Vehículos
      </Link>
      <div className="mb-6 flex flex-wrap items-center gap-3">
        <h1 className="wide text-2xl font-extrabold">{title}</h1>
        {v && <StatusBadge status={v.status} />}
      </div>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_18rem]">
        <div className="space-y-6">
          <Card title="Fotos" description={v ? `${v.photos.length} ${v.photos.length === 1 ? "foto" : "fotos"}` : "Se suben al guardar el vehículo"}>
            <PhotoManager
              photos={v?.photos ?? []}
              pending={pending}
              uploading={upload.isPending}
              onAdd={addPhotos}
              onRemovePending={(i) => setPending((p) => p.filter((_, j) => j !== i))}
              onReorder={(ids) => reorder.mutate(ids)}
              onDelete={setPhotoToDelete}
            />
          </Card>

          <Card title="Identificación">
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Marca" error={err("brandId")}>
                {(p) => <Select {...p} value={form.brandId || ""} onChange={(e) => set("brandId", Number(e.target.value))} options={brandOptions} placeholder="Elige una marca" />}
              </Field>
              <Field label="Modelo" error={err("modelId")} hint={form.brandId ? <AddModel brandId={form.brandId} onAdded={(m) => set("modelId", m.id)} /> : undefined}>
                {(p) => <Select {...p} value={form.modelId || ""} onChange={(e) => set("modelId", Number(e.target.value))} options={modelOptions} placeholder={form.brandId ? "Elige un modelo" : "Primero elige la marca"} disabled={!form.brandId} />}
              </Field>
              <Field label="Versión" hint="Ej.: XLE 2.0 AWD, GLX 1.6 MT">
                {(p) => <Input {...p} value={form.version} onChange={(e) => set("version", e.target.value)} />}
              </Field>
              <Field label="Año" error={err("year")}>
                {(p) => <Input {...p} inputMode="numeric" value={form.year || ""} onChange={(e) => set("year", parseNumber(e.target.value))} className="tabular" />}
              </Field>
            </div>
          </Card>

          <Card title="Precio y kilometraje">
            <div className="grid gap-4 sm:grid-cols-3">
              <Field label="Precio (CLP)" error={err("price")}>
                {(p) => (
                  <div className="relative">
                    <span className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted">$</span>
                    <Input {...p} inputMode="numeric" value={form.price ? number(form.price) : ""} onChange={(e) => set("price", parseNumber(e.target.value))} className="tabular pl-6 font-semibold" />
                  </div>
                )}
              </Field>
              <Field label="Precio en UF" hint="Opcional">
                {(p) => <Input {...p} inputMode="decimal" value={form.priceUf ?? ""} onChange={(e) => set("priceUf", e.target.value ? Number(e.target.value.replace(",", ".")) || null : null)} className="tabular" />}
              </Field>
              <Field label="Kilometraje" error={err("km")}>
                {(p) => <Input {...p} inputMode="numeric" value={form.km ? number(form.km) : ""} onChange={(e) => set("km", parseNumber(e.target.value))} className="tabular" placeholder="0" />}
              </Field>
            </div>
          </Card>

          <Card title="Datos técnicos">
            <div className="grid gap-4 sm:grid-cols-3">
              <Field label="Carrocería" error={err("body")}>{(p) => <Select {...p} value={form.body} onChange={(e) => set("body", e.target.value)} options={o?.bodies ?? []} />}</Field>
              <Field label="Transmisión" error={err("transmission")}>{(p) => <Select {...p} value={form.transmission} onChange={(e) => set("transmission", e.target.value)} options={o?.transmissions ?? []} />}</Field>
              <Field label="Combustible" error={err("fuel")}>{(p) => <Select {...p} value={form.fuel} onChange={(e) => set("fuel", e.target.value)} options={o?.fuels ?? []} />}</Field>
              <Field label="Tracción" error={err("drivetrain")}>{(p) => <Select {...p} value={form.drivetrain} onChange={(e) => set("drivetrain", e.target.value)} options={o?.drivetrains ?? []} />}</Field>
              <Field label="Motor (cc)">{(p) => <Input {...p} inputMode="numeric" value={form.engineCc || ""} onChange={(e) => set("engineCc", parseNumber(e.target.value))} className="tabular" />}</Field>
              <Field label="Puertas">{(p) => <Input {...p} inputMode="numeric" value={form.doors || ""} onChange={(e) => set("doors", parseNumber(e.target.value))} className="tabular" />}</Field>
              <Field label="Color">{(p) => <Input {...p} value={form.color} onChange={(e) => set("color", e.target.value)} />}</Field>
              <Field label="Patente">{(p) => <Input {...p} value={form.plate} onChange={(e) => set("plate", e.target.value.toUpperCase())} className="uppercase tabular" placeholder="ABCD12" />}</Field>
              <Field label="Patente en el sitio">{(p) => <Select {...p} value={form.plateVisibility} onChange={(e) => set("plateVisibility", e.target.value)} options={o?.plateVisibilities ?? []} />}</Field>
            </div>
          </Card>

          <Card title="Equipamiento" description="Marca lo que tiene. Se muestra como checklist en la ficha.">
            <EquipmentInput value={form.equipment} onChange={(eq) => set("equipment", eq)} />
          </Card>

          <Card title="Descripción" description="Cuenta lo que un comprador quiere saber: dueños, mantenciones, detalles.">
            <Field label="Texto de la ficha">
              {(p) => <Textarea {...p} rows={7} value={form.description} onChange={(e) => set("description", e.target.value)} placeholder="Único dueño, mantenciones al día en concesionario…" />}
            </Field>
          </Card>
        </div>

        {/* Columna de publicación */}
        <aside className="space-y-4 lg:sticky lg:top-8 lg:self-start">
          <Card title="Publicación">
            <div className="space-y-4">
              <Field label="Estado" error={err("status")} hint={form.status === "borrador" ? "Los borradores no se ven en el sitio." : undefined}>
                {(p) => <Select {...p} value={form.status} onChange={(e) => set("status", e.target.value as VehicleInput["status"])} options={o?.statuses ?? []} />}
              </Field>
              <Switch checked={form.featured} onChange={(c) => set("featured", c)} label="Destacado" description="Aparece primero en el inicio." />
              <Button type="submit" className="w-full" size="lg" loading={save.isPending || upload.isPending}>
                {vehicleId ? "Guardar cambios" : "Crear vehículo"}
              </Button>
              <p className="text-center text-xs text-muted">
                {hasChanges ? "Hay cambios sin guardar" : vehicleId ? "Todo guardado" : ""} <kbd className="ml-1 rounded border border-line px-1">⌘S</kbd>
              </p>
            </div>
          </Card>
          {v && v.status !== "borrador" && (
            <a href={`/auto/${v.slug}-${v.id}`} target="_blank" rel="noopener" className="flex items-center justify-center gap-2 rounded-lg border border-line bg-surface px-4 py-3 font-medium hover:border-ink">
              <ExternalLink className="size-4" /> Ver en el sitio
            </a>
          )}
        </aside>
      </div>

      <ConfirmDialog
        open={photoToDelete !== null}
        title="¿Eliminar esta foto?"
        confirmLabel="Eliminar foto"
        danger
        loading={deletePhoto.isPending}
        onCancel={() => setPhotoToDelete(null)}
        onConfirm={() => photoToDelete && deletePhoto.mutate(photoToDelete)}
      />
      <ConfirmDialog
        open={blocker.state === "blocked"}
        title="Tienes cambios sin guardar"
        confirmLabel="Salir sin guardar"
        danger
        onCancel={() => blocker.reset?.()}
        onConfirm={() => blocker.proceed?.()}
      >
        Si sales ahora se perderán los cambios de este vehículo.
      </ConfirmDialog>
    </form>
  );
}

/** Permite agregar un modelo que no está en la lista sin salir del formulario. */
function AddModel({ brandId, onAdded }: { brandId: number; onAdded: (m: Model) => void }) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const qc = useQueryClient();
  const create = useMutation({
    mutationFn: () => api.post<Model>(`/admin/brands/${brandId}/models`, { name }),
    onSuccess: (m) => {
      qc.invalidateQueries({ queryKey: ["models", brandId] });
      onAdded(m);
      setOpen(false);
      setName("");
      toast.success(`Modelo «${m.name}» agregado`);
    },
    onError: (e) => toast.error(e instanceof ApiError ? e.message : "No se pudo agregar el modelo"),
  });

  if (!open) {
    return <button type="button" onClick={() => setOpen(true)} className="font-medium text-brand hover:underline">¿No está? Agrégalo</button>;
  }
  return (
    <span className="mt-1 flex gap-2">
      <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Nombre del modelo" autoFocus aria-label="Nombre del modelo nuevo"
        onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); if (name.trim()) create.mutate(); } }} />
      <Button size="md" variant="secondary" loading={create.isPending} disabled={!name.trim()} onClick={() => create.mutate()}>Agregar</Button>
    </span>
  );
}
