import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field, Input, Select } from "@/components/ui/field";
import { Card, PageHeader, Skeleton } from "@/components/ui/misc";
import { ApiError, type Role, type User, api } from "@/lib/api";

const roles = [
  { value: "vendedor", label: "Vendedor: vehículos" },
  { value: "admin", label: "Administrador: todo" },
];

export function UsersPage() {
  const qc = useQueryClient();
  const users = useQuery({ queryKey: ["users"], queryFn: () => api.get<User[]>("/admin/users") });
  const [role, setRole] = useState<Role>("vendedor");

  const create = useMutation({
    mutationFn: (body: { name: string; email: string; password: string; role: Role }) => api.post<User>("/admin/users", body),
    onSuccess: (u) => {
      qc.invalidateQueries({ queryKey: ["users"] });
      toast.success(`${u.name} ya puede entrar al panel`);
    },
    onError: (e) => toast.error(e instanceof ApiError ? e.message : "No se pudo crear el usuario"),
  });

  function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const formEl = e.currentTarget;
    const f = new FormData(formEl);
    create.mutate(
      { name: String(f.get("name")), email: String(f.get("email")), password: String(f.get("password")), role },
      { onSuccess: () => formEl.reset() },
    );
  }

  return (
    <>
      <PageHeader title="Usuarios" description="Quién puede entrar al panel." />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <Card title="Equipo">
          {users.isLoading ? (
            <Skeleton className="h-24" />
          ) : (
            <ul className="-my-3 divide-y divide-line">
              {users.data?.map((u) => (
                <li key={u.id} className="flex items-center justify-between gap-4 py-3">
                  <div className="min-w-0">
                    <p className="truncate font-semibold">{u.name}</p>
                    <p className="truncate text-xs text-muted">{u.email}</p>
                  </div>
                  <span className="shrink-0 rounded-full bg-sunken px-2.5 py-1 text-xs font-semibold text-ink-soft">
                    {u.role === "admin" ? "Administrador" : "Vendedor"}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </Card>
        <Card title="Invitar a alguien" description="Comparte el email y la contraseña por un canal privado.">
          <form onSubmit={onSubmit} className="space-y-4">
            <Field label="Nombre">{(p) => <Input {...p} name="name" required />}</Field>
            <Field label="Email">{(p) => <Input {...p} name="email" type="email" required />}</Field>
            <Field label="Contraseña inicial" hint="Mínimo 10 caracteres.">{(p) => <Input {...p} name="password" type="text" minLength={10} required autoComplete="off" />}</Field>
            <Field label="Rol">{(p) => <Select {...p} value={role} onChange={(e) => setRole(e.target.value as Role)} options={roles} />}</Field>
            <Button type="submit" className="w-full" loading={create.isPending}>Crear usuario</Button>
          </form>
        </Card>
      </div>
    </>
  );
}
