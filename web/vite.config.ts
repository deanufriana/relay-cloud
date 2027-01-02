/// <reference types="vite-ssg" />
import { writeFileSync } from "node:fs";
import { fileURLToPath, URL } from "node:url";
import { defineConfig, lazyPlugins } from "vite-plus";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: lazyPlugins(() => [vue(), tailwindcss()]),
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
      "/terms",
      "/delete-account",
      "/en",
      "/en/pricing",
      "/en/download",
      "/en/signup",
      "/en/help",
      "/en/privacy",
      "/en/terms",
      "/en/delete-account",
    ],
    // Save the un-prerendered shell before vite-ssg overwrites dist/index.html
    // with HomePage, so nginx can serve it for dynamic/SPA routes without flashing home.
    onBeforePageRender(route, indexHTML) {
      if (route === "/") {
        writeFileSync(fileURLToPath(new URL("./dist/spa.html", import.meta.url)), indexHTML);
      }
      return indexHTML;
    },
  },
});
