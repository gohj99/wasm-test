import {
  CreateWebWorkerMLCEngine,
  hasModelInCache,
  prebuiltAppConfig
} from "@mlc-ai/web-llm";

const worker = new Worker(
  new URL("./webllm-worker.js", import.meta.url),
  { type: "module" }
);

let engine;
let activeModelID;
let gpuCapabilities = {
  webgpu: false,
  shaderF16: false
};

function dispatch(name, detail = {}) {
  window.dispatchEvent(new CustomEvent(name, { detail }));
}

function dispatchAction(name, detail = {}) {
  dispatch("toolbox-ai-action", { name, ...detail });
}

async function detectGPUCapabilities() {
  if (!("gpu" in navigator)) {
    return gpuCapabilities;
  }

  try {
    const adapter = await navigator.gpu.requestAdapter();
    gpuCapabilities = {
      webgpu: Boolean(adapter),
      shaderF16: Boolean(adapter?.features?.has("shader-f16"))
    };
  } catch {
    gpuCapabilities = { webgpu: false, shaderF16: false };
  }
  return gpuCapabilities;
}

async function publishModelList() {
  const models = getAvailableModels();
  await detectGPUCapabilities();
  window.webLLM = {
    available: gpuCapabilities.webgpu,
    shaderF16: gpuCapabilities.shaderF16,
    models,
    preferredModelID: preferredModelID()
  };
  window.dispatchEvent(new CustomEvent("toolbox-ai-models", {
    detail: {
      models,
      shaderF16: gpuCapabilities.shaderF16,
      preferredModelID: preferredModelID()
    }
  }));
  dispatchAction("capabilities", {
    message: gpuCapabilities.shaderF16 ? "shader-f16 supported" : "shader-f16 unavailable"
  });
}

export function getAvailableModels() {
  return prebuiltAppConfig.model_list
    .map((model) => ({
      id: model.model_id,
      vramRequiredMB: model.vram_required_MB
    }));
}

async function getEngine(modelID) {
  if (!(await detectGPUCapabilities()).webgpu) {
    throw new Error("This browser does not support WebGPU. Use a WebGPU-capable browser or configure a WASM fallback.");
  }

  if (engine && activeModelID === modelID) {
    return engine;
  }

  if (engine) {
    await engine.unload();
    engine = undefined;
    activeModelID = undefined;
  }

  try {
    const cached = await hasModelInCache(modelID, prebuiltAppConfig).catch(() => false);
    dispatch("toolbox-ai-cache", {
      modelID,
      cached,
      text: cached ? "Using browser cache" : "Downloading model"
    });
    dispatchAction("model-cache", {
      modelID,
      cached,
      message: cached ? "Using browser cache" : "Downloading model"
    });
    engine = await CreateWebWorkerMLCEngine(worker, modelID, {
      appConfig: prebuiltAppConfig,
      initProgressCallback(progress) {
        dispatch("toolbox-ai-progress", {
          text: progress.text || "Loading local model",
          progress: progress.progress
        });
      }
    });
  } catch (error) {
    engine = undefined;
    activeModelID = undefined;
    throw error;
  }
  activeModelID = modelID;
  dispatchAction("model-ready", { modelID, message: "Model ready" });
  return engine;
}

function findModel(pattern) {
  const models = getAvailableModels();
  return models.find((model) => pattern.test(model.id));
}

function preferredModelID() {
  const f16 = findModel(/qwen3-0\.6b-q4f16/i);
  const f32 = findModel(/qwen3-0\.6b-q4f32/i);
  return (gpuCapabilities.shaderF16 ? f16 : f32)?.id || f16?.id || f32?.id || "";
}

async function resolveModelID(modelID) {
  const models = getAvailableModels();
  if (modelID && modelID !== "auto" && models.some((model) => model.id === modelID)) {
    return modelID;
  }

  const qwen3 = preferredModelID();
  if (!qwen3) {
    throw new Error("The installed WebLLM build does not provide a Qwen3 model. Check window.webLLM.models or add a custom appConfig.");
  }
  return qwen3;
}

export async function generate({ modelID, prompt }) {
  const automatic = !modelID || modelID === "auto";
  let selectedModelID = await resolveModelID(modelID);
  let runtime;

  try {
    runtime = await getEngine(selectedModelID);
  } catch (error) {
    const fallback = findModel(/qwen3-0\.6b-q4f32/i)?.id;
    const shaderError = /GPUPipelineError|ShaderModule|shader-f16|index_kernel/i.test(String(error));
    if (!automatic || !shaderError || !fallback || fallback === selectedModelID) {
      throw error;
    }
    selectedModelID = fallback;
    dispatch("toolbox-ai-progress", {
      text: "FP16 shader failed; retrying with q4f32"
    });
    dispatchAction("model-fallback", {
      modelID: fallback,
      message: "FP16 shader failed; retrying with q4f32"
    });
    runtime = await getEngine(selectedModelID);
  }

  const stream = await runtime.chat.completions.create({
    messages: [{ role: "user", content: prompt }],
    stream: true,
    temperature: 0.7,
    max_tokens: 512
  });

  const tokens = [];
  for await (const chunk of stream) {
    const token = chunk.choices[0]?.delta?.content || "";
    if (token) {
      tokens.push(token);
      dispatch("toolbox-ai-token", { token });
    }
  }
  return {
    modelID: selectedModelID,
    response: tokens.join("")
  };
}

window.addEventListener("toolbox-ai-request", async (event) => {
  const { modelID, model, prompt } = event.detail;
  const requestedModelID = modelID || model || "auto";

  try {
    dispatchAction("generation-started", { modelID: requestedModelID });
    const result = await generate({ modelID: requestedModelID, prompt });
    dispatch("toolbox-ai-complete", {
      requestedModelID,
      modelID: result.modelID,
      prompt,
      response: result.response
    });
    dispatch("toolbox-ai-done", {
      requestedModelID,
      modelID: result.modelID
    });
  } catch (error) {
    dispatch("toolbox-ai-error", {
      requestedModelID,
      modelID: activeModelID || "",
      prompt,
      message: error instanceof Error ? error.message : String(error)
    });
  }
});

void publishModelList();
