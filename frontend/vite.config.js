import { defineConfig } from "vite";

import path from "path";

import react from "@vitejs/plugin-react";
import wails from "@wailsio/runtime/plugins/vite";
import tailwindcss from '@tailwindcss/vite'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    react(),
    wails("./bindings"),
    tailwindcss(),
  ],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "./src"),
      "@bindings": path.resolve(import.meta.dirname, "./bindings/github.com/M4elstr0m/TarkovMapTracker/backend"),
      "@assets": path.resolve(import.meta.dirname, "./assets"),
      "@components": path.resolve(import.meta.dirname, "./src/components"),
      "@pages": path.resolve(import.meta.dirname, "./src/pages"),
      "@locales": path.resolve(import.meta.dirname, "./src/locales"),
    },
  },
});
