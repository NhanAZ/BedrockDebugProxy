import { defineConfig } from "vite";
import path from "node:path";
import { readFileSync } from "node:fs";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  root: import.meta.dirname,
  publicDir: false,
  base: "./",
  plugins: [
    react(),
    tailwindcss(),
    {
      name: "viewer-logo",
      generateBundle() {
        this.emitFile({
          type: "asset",
          fileName: "assets/original-logo.png",
          source: readFileSync(path.resolve(import.meta.dirname, "../../assets/original-logo.png")),
        });
      },
    },
  ],
  resolve: { alias: { "@": path.resolve(import.meta.dirname, "../src") } },
  build: {
    outDir: path.resolve(import.meta.dirname, "../../../../desktop/dist"),
    emptyOutDir: true,
    assetsInlineLimit: 0,
  },
});
