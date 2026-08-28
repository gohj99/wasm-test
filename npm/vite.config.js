import { defineConfig } from "vite";
import { resolve } from "node:path";

export default defineConfig({
  base: "./",
  build: {
    outDir: resolve(import.meta.dirname, "../webllm-dist"),
    emptyOutDir: true,
    lib: {
      entry: resolve(import.meta.dirname, "src/webllm.js"),
      formats: ["es"],
      fileName: () => "webllm.js"
    },
    rollupOptions: {
      output: {
        assetFileNames: "assets/[name]-[hash][extname]",
        chunkFileNames: "assets/[name]-[hash].js"
      }
    }
  }
});
