import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field, Input, Textarea } from "@/components/ui/field";
import { Card, PageHeader, Skeleton } from "@/components/ui/misc";
import { ApiError, type SiteSettings, api } from "@/lib/api";
import { applyBrand } from "@/lib/session";

type TextKey = { [K in keyof SiteSettings]: SiteSettings[K] extends string ? K : never }[keyof SiteSettings];

export function SettingsPage() {
  const query = useQuery({ queryKey: ["settings"], queryFn: () => api.get<SiteSettings>("/admin/settings") });
  if (!query.data) return <div className="space-y-4"><Skeleton className="h-10 w-64" /><Skeleton className="h-80" /></div>;
  return <SettingsForm initial={query.data} />;
}

function SettingsForm({ initial }: { initial: SiteSettings }) {
  const qc = useQueryClient();
  const [form, setForm] = useState(initial);

  const save = useMutation({
    mutationFn: (s: SiteSettings) => api.put<SiteSettings>("/admin/settings", s),
    onSuccess: (s) => {
      qc.setQueryData(["settings"], s);
      qc.invalidateQueries({ queryKey: ["me"] });
      applyBrand(s.brandColor);
      toast.success("Ajustes guardados. Ya se ven en tu sitio.");
    },
    onError: (e) => toast.error(e instanceof ApiError ? e.message : "No se pudieron guardar los ajustes"),
  });

  const text = (key: TextKey, label: string, opts: { hint?: string; placeholder?: string; type?: string } = {}) => (
    <Field label={label} hint={opts.hint}>
      {(p) => <Input {...p} type={opts.type ?? "text"} value={form[key]} placeholder={opts.placeholder} onChange={(e) => setForm({ ...form, [key]: e.target.value })} />}
    </Field>
  );

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate(form);
  }

  return (
    <form onSubmit={onSubmit}>
      <PageHeader title="Ajustes del sitio" description="Identidad, contacto y textos de tu página." actions={<Button type="submit" loading={save.isPending}>Guardar ajustes</Button>} />
      <div className="grid gap-6 lg:grid-cols-2">
        <Card title="Identidad">
          <div className="space-y-4">
            {text("name", "Nombre de la automotora")}
            {text("tagline", "Frase corta", { hint: "Aparece en el pie y en los resultados de Google." })}
            <Field label="Color de marca" hint="Botones, enlaces y acentos del sitio se derivan de este color.">
              {(p) => (
                <div className="flex items-center gap-3">
                  <input {...p} type="color" value={form.brandColor} onChange={(e) => setForm({ ...form, brandColor: e.target.value.toUpperCase() })} className="h-9 w-12 cursor-pointer rounded-md border border-line-strong p-1" />
                  <Input value={form.brandColor} onChange={(e) => setForm({ ...form, brandColor: e.target.value })} className="w-28 tabular uppercase" aria-label="Color en hexadecimal" />
                </div>
              )}
            </Field>
            {text("logoUrl", "URL del logo", { placeholder: "https://…/logo.svg", hint: "Opcional. Sin logo se muestra la inicial con tu color." })}
          </div>
        </Card>

        <Card title="Inicio">
          <div className="space-y-4">
            {text("heroTitle", "Título principal")}
            <Field label="Bajada">
              {(p) => <Textarea {...p} rows={3} className="min-h-0" value={form.heroSubtitle} onChange={(e) => setForm({ ...form, heroSubtitle: e.target.value })} />}
            </Field>
            <Field label="Días que un vendido sigue visible" hint="Con la cinta «Vendido». Después sale del listado y su URL redirige a autos similares. 0 = sale de inmediato.">
              {(p) => <Input {...p} type="number" min={0} max={90} value={form.soldDays} onChange={(e) => setForm({ ...form, soldDays: Number(e.target.value) })} className="w-24 tabular" />}
            </Field>
          </div>
        </Card>

        <Card title="Contacto">
          <div className="grid gap-4 sm:grid-cols-2">
            {text("whatsapp", "WhatsApp", { placeholder: "+56 9 1234 5678", hint: "Recibe las consultas de cada auto." })}
            {text("phone", "Teléfono", { type: "tel" })}
            {text("email", "Email", { type: "email" })}
            {text("hours", "Horario de atención")}
          </div>
        </Card>

        <Card title="Ubicación">
          <div className="grid gap-4 sm:grid-cols-2">
            {text("address", "Dirección")}
            {text("city", "Ciudad")}
            <div className="sm:col-span-2">{text("mapUrl", "Enlace de Google Maps", { placeholder: "https://maps.app.goo.gl/…" })}</div>
          </div>
        </Card>

        <Card title="Redes sociales" className="lg:col-span-2">
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {text("instagram", "Instagram", { placeholder: "https://instagram.com/…" })}
            {text("facebook", "Facebook", { placeholder: "https://facebook.com/…" })}
            {text("tiktok", "TikTok", { placeholder: "https://tiktok.com/@…" })}
            {text("youtube", "YouTube", { placeholder: "https://youtube.com/@…" })}
          </div>
        </Card>
      </div>
    </form>
  );
}
