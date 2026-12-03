import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// El panel se sirve en /admin/ y su build se embebe en el binario Go.
export default defineConfig({
  base: "/admin/",
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  build: {
    outDir: "../internal/web/admin_dist",
    emptyOutDir: true,
    sourcemap: false,
  },
  server: {
    port: 5173,
    // En desarrollo, la API y las fotos las sirve `autto serve --dev`.
    proxy: {
      "/api": { target: "http://localhost:8080", changeOrigin: false },
      "/media": "http://localhost:8080",
    },
  },
});
