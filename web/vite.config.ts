/// <reference types="vite-ssg" />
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
      "/media": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
      "/updates": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
  lint: {
    ignorePatterns: ["node_modules/**", "dist/**"],
  },
  fmt: {
    ignorePatterns: ["node_modules/**", "dist/**"],
  },
  ssgOptions: {
    formatting: "none",
    includedRoutes: () => [
      "/",
      "/pricing",
      "/download",
      "/signup",
      "/help",
      "/privacy",
      "/delete-account",
      "/en",
      "/en/pricing",
      "/en/download",
      "/en/signup",
      "/en/help",
      "/en/privacy",
      "/en/delete-account",
    ],
  },
});
