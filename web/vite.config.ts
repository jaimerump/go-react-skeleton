import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

// The browser always calls a relative `/api` (VITE_API_URL is intentionally
// empty); in dev this proxy forwards to the api container, so the frontend is
// host-agnostic and CORS-free across every instance/port (ADR 0004 / ADR 0005).
// The API serves routes at the root (e.g. `/greeting/{name}`), so the `/api`
// prefix is stripped before forwarding.
//
// The container always serves on 5173; the host-side port comes from the
// Tilt/Compose port formula. WEB_PORT is that host port, used only so the HMR
// websocket client connects back through the mapping.
const hmrClientPort = Number(process.env.WEB_PORT) || 8080;

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": {
        target: "http://api:8000",
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ""),
      },
    },
    hmr: { clientPort: hmrClientPort },
  },
  test: {
    environment: "jsdom",
    globals: false,
    setupFiles: ["./src/test/setup.ts"],
  },
});
