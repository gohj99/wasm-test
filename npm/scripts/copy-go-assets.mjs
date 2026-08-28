import { copyFile, mkdir } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const npmDir = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const projectDir = resolve(npmDir, "..");
const outputDir = resolve(projectDir, "webllm-dist");

await mkdir(outputDir, { recursive: true });

for (const file of ["main.wasm", "wasm_exec.js"]) {
  await copyFile(resolve(projectDir, file), resolve(outputDir, file));
}

console.log("Copied Go WASM assets to webllm-dist");
