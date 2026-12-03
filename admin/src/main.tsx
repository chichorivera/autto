import "./index.css";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { Navigate, RouterProvider, createBrowserRouter } from "react-router";
import { Toaster } from "sonner";
import { ApiError } from "./lib/api";
import { AppShell } from "./routes/app-shell";
import { LoginPage } from "./routes/login";
import { SetupPage } from "./routes/setup";
import { VehiclesPage } from "./routes/vehicles";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // Un 4xx no mejora reintentando; un fallo de red sí.
      retry: (count, err) => count < 2 && !(err instanceof ApiError && err.status >= 400 && err.status < 500),
      refetchOnWindowFocus: false,
    },
  },
});

const router = createBrowserRouter(
  [
    { path: "/setup", element: <SetupPage /> },
    { path: "/login", element: <LoginPage /> },
    {
      path: "/",
      element: <AppShell />,
      children: [
        { index: true, element: <Navigate to="/vehiculos" replace /> },
        { path: "vehiculos", element: <VehiclesPage /> },
        // Las pantallas menos frecuentes se cargan bajo demanda.
        { path: "vehiculos/nuevo", lazy: () => import("./routes/vehicle-edit").then((m) => ({ Component: m.VehicleEditPage })) },
        { path: "vehiculos/:id", lazy: () => import("./routes/vehicle-edit").then((m) => ({ Component: m.VehicleEditPage })) },
        { path: "ajustes", lazy: () => import("./routes/settings").then((m) => ({ Component: m.SettingsPage })) },
        { path: "usuarios", lazy: () => import("./routes/users").then((m) => ({ Component: m.UsersPage })) },
        { path: "*", element: <Navigate to="/vehiculos" replace /> },
      ],
    },
  ],
  { basename: "/admin" },
);

const root = document.getElementById("root");
if (!root) throw new Error("Falta el elemento #root en index.html");

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
      <Toaster position="bottom-right" richColors closeButton />
    </QueryClientProvider>
  </StrictMode>,
);
