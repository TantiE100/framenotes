import { fileURLToPath } from "node:url";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { mockMedia } from "./plugins/media.ts";

export default defineConfig(({ mode }) => ({
  plugins: [react(), ...(mode === "mock" ? [mockMedia()] : [])],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    host: "localhost",
    port: 5173,
    strictPort: true,
    proxy: mode === "mock" ? undefined : { "/api": { target: "http://localhost:8080", changeOrigin: false } },
  },
  build: { target: "es2023", sourcemap: false },
}));
