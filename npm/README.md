# WebLLM build layer

This directory contains the Node.js-only build tooling for the browser AI runtime.
It does not run in production. `npm run build` creates `../webllm-dist`, which is
served as static files together with the Go WASM application. The build also
copies `main.wasm` and `wasm_exec.js` into that directory for packaging.

## Commands

```powershell
cd npm
npm install
npm run build
```

The application loads the output through `../webllm-dist/webllm.js`.

## Runtime contract

The browser UI dispatches `toolbox-ai-request` with:

```javascript
{ modelID: "a WebLLM Qwen3 model id", prompt: "..." }
```

The adapter dispatches:

- `toolbox-ai-progress`
- `toolbox-ai-token`
- `toolbox-ai-done`
- `toolbox-ai-error`

Inspect `window.webLLM.models` in a WebGPU-capable browser after loading the
page to find the exact Qwen3 model IDs supported by the installed WebLLM version.
