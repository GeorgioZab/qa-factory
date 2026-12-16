/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// В разработке /api проксируется на Go API, в проде это делает nginx.
export default defineConfig({
  plugins: [react()],
  server: { port: 5173, proxy: { "/api": process.env.API_URL ?? "http://localhost:8080" } },
  test: { environment: "jsdom", globals: true, setupFiles: ["src/setupTests.ts"] },
});
