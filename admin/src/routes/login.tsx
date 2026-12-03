import { useQueryClient } from "@tanstack/react-query";
import { Check } from "lucide-react";
import { type FormEvent, useState } from "react";
import { Navigate, useLocation, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Field, Input } from "@/components/ui/field";
import { ApiError, api } from "@/lib/api";
import { useDemoMode, useMe, useSetupNeeded } from "@/lib/session";

export function AuthLayout({ title, description, children }: { title: string; description: string; children: React.ReactNode }) {
  return (
    <main className="grid min-h-dvh place-items-center px-4 py-12">
      <div className="w-full max-w-sm">
        <p className="wide text-lg font-extrabold">Autto</p>
        <h1 className="mt-8 wide text-2xl font-extrabold">{title}</h1>
        <p className="mt-1.5 text-muted">{description}</p>
        <div className="mt-8">{children}</div>
      </div>
    </main>
  );
}

export function LoginPage() {
  const me = useMe();
  const setup = useSetupNeeded();
  const demo = useDemoMode();
  const navigate = useNavigate();
  const location = useLocation();
  const qc = useQueryClient();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  if (setup.data) return <Navigate to="/setup" replace />;
  if (me.data) return <Navigate to="/vehiculos" replace />;

  async function signIn(request: () => Promise<unknown>) {
    setLoading(true);
    setError("");
    try {
      await request();
      await qc.invalidateQueries({ queryKey: ["me"] });
      const from = (location.state as { from?: string } | null)?.from;
      navigate(from ?? "/vehiculos", { replace: true });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo iniciar sesión");
    } finally {
      setLoading(false);
    }
  }

  function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    void signIn(() => api.post("/admin/session", { email: form.get("email"), password: form.get("password") }));
  }

  const errorBox = error && (
    <p role="alert" className="rounded-md bg-[color-mix(in_oklab,var(--danger)_8%,white)] px-3 py-2 text-sm text-danger">{error}</p>
  );

  if (demo.data) {
    return (
      <AuthLayout title="Prueba el panel" description="Así administra su stock una automotora con Autto.">
        <ul className="space-y-3 text-sm text-ink-soft">
          {[
            "Entras como vendedor: puedes publicar, editar y ordenar fotos.",
            "Los datos son ficticios y vuelven a su estado inicial cada hora.",
            "Las fotos que subas se ven en el panel, pero no se publican en el sitio.",
          ].map((item) => (
            <li key={item} className="flex gap-2.5">
              <Check className="mt-0.5 size-4 shrink-0 text-brand" aria-hidden="true" />
              {item}
            </li>
          ))}
        </ul>
        <div className="mt-8 space-y-4">
          {errorBox}
          <Button size="lg" className="w-full" loading={loading} onClick={() => void signIn(() => api.post("/demo/session", {}))}>
            Entrar al demo
          </Button>
        </div>
      </AuthLayout>
    );
  }

  return (
    <AuthLayout title="Inicia sesión" description="Administra el stock y los ajustes de tu sitio.">
      <form onSubmit={onSubmit} className="space-y-4">
        <Field label="Email">{(p) => <Input {...p} name="email" type="email" autoComplete="email" required autoFocus />}</Field>
        <Field label="Contraseña">{(p) => <Input {...p} name="password" type="password" autoComplete="current-password" required />}</Field>
        {errorBox}
        <Button type="submit" size="lg" className="w-full" loading={loading}>Entrar</Button>
      </form>
      <p className="mt-6 text-xs text-muted">
        ¿Olvidaste la contraseña? En el servidor ejecuta <code className="rounded bg-sunken px-1 py-0.5">autto user password -email tu@email</code>
      </p>
    </AuthLayout>
  );
}
