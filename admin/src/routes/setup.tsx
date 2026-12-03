import { useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { Navigate, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Field, Input } from "@/components/ui/field";
import { ApiError, api } from "@/lib/api";
import { useSetupNeeded } from "@/lib/session";
import { AuthLayout } from "./login";

/** Asistente de primera ejecución: crea el admin y la identidad básica del sitio. */
export function SetupPage() {
  const setup = useSetupNeeded();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [color, setColor] = useState("#1F4FD1");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  if (setup.isLoading) return null;
  if (setup.data === false) return <Navigate to="/login" replace />;

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setLoading(true);
    setError("");
    try {
      await api.post("/setup", {
        siteName: f.get("siteName"),
        whatsapp: f.get("whatsapp"),
        brandColor: color,
        name: f.get("name"),
        email: f.get("email"),
        password: f.get("password"),
      });
      qc.setQueryData(["setup"], false);
      await qc.invalidateQueries({ queryKey: ["me"] });
      navigate("/vehiculos/nuevo", { replace: true });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo completar la configuración");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthLayout title="Configura tu sitio" description="Dos minutos y queda listo para publicar tu primer auto.">
      <form onSubmit={onSubmit} className="space-y-6">
        <fieldset className="space-y-4">
          <legend className="mb-3 text-xs font-bold text-muted">Tu automotora</legend>
          <Field label="Nombre de la automotora">{(p) => <Input {...p} name="siteName" required autoFocus placeholder="Autos del Sur" />}</Field>
          <Field label="WhatsApp" hint="Con código de país. Aquí llegan las consultas de cada auto.">
            {(p) => <Input {...p} name="whatsapp" inputMode="tel" placeholder="+56 9 1234 5678" />}
          </Field>
          <Field label="Color de marca">
            {(p) => (
              <div className="flex items-center gap-3">
                <input {...p} type="color" value={color} onChange={(e) => setColor(e.target.value.toUpperCase())} className="h-9 w-12 cursor-pointer rounded-md border border-line-strong bg-surface p-1" />
                <span className="tabular text-muted">{color}</span>
              </div>
            )}
          </Field>
        </fieldset>
        <fieldset className="space-y-4">
          <legend className="mb-3 text-xs font-bold text-muted">Tu cuenta de administrador</legend>
          <Field label="Tu nombre">{(p) => <Input {...p} name="name" required autoComplete="name" />}</Field>
          <Field label="Email">{(p) => <Input {...p} name="email" type="email" required autoComplete="email" />}</Field>
          <Field label="Contraseña" hint="Mínimo 10 caracteres.">
            {(p) => <Input {...p} name="password" type="password" required minLength={10} autoComplete="new-password" />}
          </Field>
        </fieldset>
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
        <Button type="submit" size="lg" className="w-full" loading={loading}>Crear sitio</Button>
      </form>
    </AuthLayout>
  );
}
