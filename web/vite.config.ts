import { fileURLToPath, URL } from "node:url";
import { defineConfig } from "vite-plus";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
      "/updates": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
  ssgOptions: {
    formatting: "none",
    includedRoutes: () => ["/", "/pricing", "/download", "/signup", "/help"],
  },
});
