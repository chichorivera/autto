// Cliente de la API del panel. Tipos espejo de los structs de Go (internal/…).

export type Status = "borrador" | "disponible" | "reservado" | "vendido";
export type Role = "admin" | "vendedor";

export interface Option {
  value: string;
  label: string;
}

export interface Photo {
  id: number;
  vehicleId: number;
  key: string;
  width: number;
  height: number;
  position: number;
  alt: string;
}

export interface Vehicle {
  id: number;
  slug: string;
  brandId: number;
  brandName: string;
  brandSlug: string;
  modelId: number;
  modelName: string;
  modelSlug: string;
  version: string;
  year: number;
  km: number;
  price: number;
  priceUf: number | null;
  fuel: string;
  transmission: string;
  body: string;
  drivetrain: string;
  color: string;
  doors: number;
  engineCc: number;
  plate: string;
  plateVisibility: string;
  description: string;
  equipment: string[];
  status: Status;
  featured: boolean;
  publishedAt: string | null;
  soldAt: string | null;
  updatedAt: string;
  photos: Photo[];
}

/** Campos editables que acepta POST/PUT /vehicles. */
export type VehicleInput = Pick<
  Vehicle,
  | "brandId" | "modelId" | "version" | "year" | "km" | "price" | "priceUf" | "fuel"
  | "transmission" | "body" | "drivetrain" | "color" | "doors" | "engineCc" | "plate"
  | "plateVisibility" | "description" | "equipment" | "status" | "featured"
>;

export interface Page<T> {
  items: T[];
  total: number;
  page: number;
  perPage: number;
  totalPages: number;
}

export interface Brand {
  id: number;
  name: string;
  slug: string;
}

export interface Model {
  id: number;
  brandId: number;
  name: string;
  slug: string;
}

export interface User {
  id: number;
  email: string;
  name: string;
  role: Role;
  createdAt: string;
}

export interface Me {
  user: User;
  site: { name: string; brandColor: string; url: string };
  version: string;
  /** Solo en modo demo: cuándo vuelven los datos a su estado inicial. */
  demo?: { nextReset: string };
}

export interface Options {
  statuses: Option[];
  fuels: Option[];
  transmissions: Option[];
  bodies: Option[];
  drivetrains: Option[];
  plateVisibilities: Option[];
}

export interface SiteSettings {
  name: string;
  tagline: string;
  logoUrl: string;
  faviconUrl: string;
  brandColor: string;
  whatsapp: string;
  phone: string;
  email: string;
  address: string;
  city: string;
  hours: string;
  mapUrl: string;
  instagram: string;
  facebook: string;
  tiktok: string;
  youtube: string;
  heroTitle: string;
  heroSubtitle: string;
  theme: string;
  soldDays: number;
  setupDone: boolean;
}

/** Error de la API con el mensaje y los errores por campo del servidor. */
export class ApiError extends Error {
  readonly status: number;
  readonly fields: Record<string, string>;

  constructor(status: number, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.fields = fields;
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = { method, credentials: "same-origin", headers: {} };
  if (body instanceof FormData) {
    init.body = body;
  } else if (body !== undefined) {
    init.body = JSON.stringify(body);
    (init.headers as Record<string, string>)["Content-Type"] = "application/json";
  }

  let res: Response;
  try {
    res = await fetch(`/api${path}`, init);
  } catch {
    throw new ApiError(0, "No hay conexión con el servidor. Revisa tu internet.");
  }
  if (res.status === 204) return undefined as T;

  const data: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    const err = (data ?? {}) as { error?: string; fields?: Record<string, string> };
    throw new ApiError(res.status, err.error ?? `Error ${res.status}`, err.fields);
  }
  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>("GET", path),
  post: <T>(path: string, body?: unknown) => request<T>("POST", path, body),
  put: <T>(path: string, body?: unknown) => request<T>("PUT", path, body),
  patch: <T>(path: string, body?: unknown) => request<T>("PATCH", path, body),
  del: <T = void>(path: string) => request<T>("DELETE", path),
};

/** URL pública de una variante de foto. */
export const photoURL = (p: Pick<Photo, "key">, width: 400 | 800 | 1600 = 400) =>
  `/media/${p.key}-${width}.webp`;
