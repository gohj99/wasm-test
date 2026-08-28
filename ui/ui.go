//go:build js && wasm

package ui

import "syscall/js"

const (
	AppID         = "toolbox-app"
	InputID       = "tool-input"
	OutputID      = "tool-output"
	RunButtonID   = "tool-run"
	ClearButtonID = "tool-clear"
	StatusID      = "tool-status"
	ActiveToolID  = "tool-active-name"
	RunCountID    = "tool-run-count"
	JSONToolID    = "tool-nav-json"
	Base64ToolID  = "tool-nav-base64"
	TextToolID    = "tool-nav-text"
	AIToolID      = "tool-nav-ai"
	IndentID      = "tool-json-indent"
	SortKeysID    = "tool-json-sort-keys"
	EncodeModeID  = "tool-base64-encode"
	DecodeModeID  = "tool-base64-decode"
	TrimLinesID   = "tool-text-trim-lines"

	RunEventName        = "toolbox-run"
	ResultEventName     = "toolbox-result"
	AIRequestEventName  = "toolbox-ai-request"
	AICompleteEventName = "toolbox-ai-complete"
	AIActionEventName   = "toolbox-ai-action"
	AIErrorEventName    = "toolbox-ai-error"
)

const appMarkup = `
<div class="toolbox-shell" x-data="{
  activeTool: 'json',
  source: '',
  result: '',
  status: 'Ready',
  runCount: 0,
  indent: '2',
  sortKeys: false,
  base64Mode: 'encode',
  trimLines: false,
  aiModels: [],
  aiModel: 'auto',
  aiCacheStatus: 'Browser cache not checked',
  aiPrompt: '',
  aiBusy: false,
  aiMessages: [
    { role: 'assistant', text: 'Local AI workspace ready. Pick a model and ask about your text.' }
  ],
  selectTool(tool) {
    this.activeTool = tool;
    this.source = '';
    this.result = '';
    this.status = 'Ready';
  },
  requestRun() {
    this.runCount++;
    this.status = 'Waiting for processor';
    this.$dispatch('` + RunEventName + `', {
      tool: this.activeTool,
      input: this.source,
      options: {
        indent: this.indent,
        sortKeys: this.sortKeys,
        base64Mode: this.base64Mode,
        trimLines: this.trimLines
      }
    });
  },
  clearAll() {
    this.source = '';
    this.result = '';
    this.status = 'Ready';
    this.aiPrompt = '';
    this.aiMessages = [{ role: 'assistant', text: 'Local AI workspace ready. Pick a model and ask about your text.' }];
  },
  sendAI() {
    const prompt = this.aiPrompt.trim();
    if (!prompt || this.aiBusy) return;
    this.aiMessages.push({ role: 'user', text: prompt });
    this.aiMessages.push({ role: 'assistant', text: '' });
    this.aiPrompt = '';
    this.aiBusy = true;
    this.status = 'Loading model';
    this.$dispatch('` + AIRequestEventName + `', { modelID: this.aiModel, prompt: prompt });
  }
}"
  x-on:keydown.window="if (activeTool !== 'ai' && ($event.ctrlKey || $event.metaKey) && $event.key === 'Enter') requestRun()"
  x-on:` + ResultEventName + `.window="result = $event.detail.output || ''; status = $event.detail.status || 'Complete'"
  x-on:toolbox-ai-progress.window="status = $event.detail.text || 'Loading model'"
  x-on:toolbox-ai-models.window="aiModels = $event.detail.models || []; if (aiModel !== 'auto' && !aiModels.some(model => model.id === aiModel)) aiModel = 'auto'"
  x-on:toolbox-ai-cache.window="aiCacheStatus = $event.detail.text || 'Browser cache unavailable'"
  x-on:toolbox-ai-token.window="aiMessages[aiMessages.length - 1].text += $event.detail.token || ''"
  x-on:toolbox-ai-done.window="aiBusy = false; status = 'Ready'"
  x-on:toolbox-ai-error.window="aiBusy = false; status = 'Error'; aiMessages[aiMessages.length - 1].text = $event.detail.message || 'Model execution failed'"
  x-init="aiModels = window.webLLM?.models || aiModels">
  <header class="toolbox-header">
    <div class="brand-lockup">
      <div class="brand-mark">TX</div>
      <div>
        <div class="eyebrow">LOCAL WORKBENCH</div>
        <h1>Text tools</h1>
      </div>
    </div>
    <div class="header-meta">
      <span class="local-status"><span class="status-dot"></span>Local only</span>
      <span class="version-label">WASM workspace</span>
    </div>
  </header>

  <div class="toolbox-layout">
    <aside class="toolbox-sidebar" aria-label="Tools">
      <div class="sidebar-heading">Toolbox</div>
      <nav class="tool-nav">
        <button id="` + JSONToolID + `" type="button" class="tool-nav-item tool-selector" data-role="tool-selector" data-tool="json" :class="{ 'is-active': activeTool === 'json' }" @click="selectTool('json')">
          <span class="tool-icon">{ }</span><span>JSON</span><span class="nav-arrow">></span>
        </button>
        <button id="` + Base64ToolID + `" type="button" class="tool-nav-item tool-selector" data-role="tool-selector" data-tool="base64" :class="{ 'is-active': activeTool === 'base64' }" @click="selectTool('base64')">
          <span class="tool-icon">64</span><span>Base64</span><span class="nav-arrow">></span>
        </button>
        <button id="` + TextToolID + `" type="button" class="tool-nav-item tool-selector" data-role="tool-selector" data-tool="text" :class="{ 'is-active': activeTool === 'text' }" @click="selectTool('text')">
          <span class="tool-icon">Aa</span><span>Text stats</span><span class="nav-arrow">></span>
        </button>
        <button id="` + AIToolID + `" type="button" class="tool-nav-item tool-selector" data-role="tool-selector" data-tool="ai" :class="{ 'is-active': activeTool === 'ai' }" @click="selectTool('ai')">
          <span class="tool-icon">AI</span><span>AI assistant</span><span class="nav-arrow">></span>
        </button>
      </nav>
      <div class="sidebar-note">
        <span class="note-label">RUNTIME</span>
        <div class="runtime-row"><span>Go WASM</span><strong>Ready</strong></div>
        <div class="runtime-row"><span>Alpine</span><strong>Active</strong></div>
      </div>
    </aside>

    <main class="toolbox-main">
      <div class="workspace-heading">
        <div>
          <div class="section-kicker">CURRENT TOOL</div>
          <h2 x-text="activeTool === 'json' ? 'JSON formatter' : activeTool === 'base64' ? 'Base64 converter' : activeTool === 'text' ? 'Text statistics' : 'AI assistant'"></h2>
        </div>
        <button id="` + ClearButtonID + `" type="button" class="quiet-button tool-clear-button" data-role="clear" @click="clearAll">Clear workspace</button>
      </div>

      <section class="control-strip" x-show="activeTool === 'json'" x-cloak>
        <label class="field-label" for="indent">Indentation</label>
        <select id="` + IndentID + `" class="compact-select tool-option" data-role="option" data-option="indent" x-model="indent">
          <option value="2">2 spaces</option><option value="4">4 spaces</option><option value="tab">Tabs</option>
        </select>
        <label class="check-control" for="` + SortKeysID + `"><input id="` + SortKeysID + `" class="tool-option" data-role="option" data-option="sort-keys" type="checkbox" x-model="sortKeys"><span>Sort keys</span></label>
      </section>
      <section class="control-strip" x-show="activeTool === 'base64'" x-cloak>
        <div class="mode-toggle" role="group" aria-label="Base64 mode">
          <button id="` + EncodeModeID + `" type="button" class="tool-option" data-role="option" data-option="base64-mode" data-value="encode" :class="{ 'is-selected': base64Mode === 'encode' }" @click="base64Mode = 'encode'">Encode</button>
          <button id="` + DecodeModeID + `" type="button" class="tool-option" data-role="option" data-option="base64-mode" data-value="decode" :class="{ 'is-selected': base64Mode === 'decode' }" @click="base64Mode = 'decode'">Decode</button>
        </div>
        <span class="control-hint">UTF-8 input</span>
      </section>
      <section class="control-strip" x-show="activeTool === 'text'" x-cloak>
        <label class="check-control" for="` + TrimLinesID + `"><input id="` + TrimLinesID + `" class="tool-option" data-role="option" data-option="trim-lines" type="checkbox" x-model="trimLines"><span>Ignore surrounding whitespace</span></label>
        <span class="control-hint">Counts will be returned by the processor</span>
      </section>

      <section class="ai-workspace" x-show="activeTool === 'ai'" x-cloak>
        <div class="ai-toolbar">
          <div>
            <div class="field-label">Local model</div>
            <select class="compact-select" x-model="aiModel" aria-label="Local model">
              <option value="auto">Auto (shader-f16 aware)</option>
              <template x-for="model in aiModels" :key="model.id">
                <option :value="model.id" x-text="model.id + ' - ' + Math.round(model.vramRequiredMB) + ' MB VRAM'"></option>
              </template>
              <option x-show="aiModels.length === 0" value="" disabled>Loading model list...</option>
            </select>
          </div>
          <div class="ai-runtime"><span class="ready-dot"></span><span x-text="aiModels.length ? aiModel : 'Model list unavailable'"></span><small x-text="aiCacheStatus"></small></div>
        </div>
        <div class="ai-thread" aria-live="polite">
          <template x-for="(message, index) in aiMessages" :key="index">
            <div class="ai-message" :class="message.role === 'user' ? 'is-user' : 'is-assistant'">
              <div class="message-role" x-text="message.role === 'user' ? 'You' : 'AI' "></div>
              <div class="message-copy" x-text="message.text"></div>
            </div>
          </template>
          <div class="ai-typing" x-show="aiBusy" x-cloak><span></span><span></span><span></span><em>Preparing local response</em></div>
        </div>
        <div class="prompt-chips">
          <button type="button" class="prompt-chip" @click="aiPrompt = 'Summarize this text in three bullets.'">Summarize text</button>
          <button type="button" class="prompt-chip" @click="aiPrompt = 'Explain the selected content in plain language.'">Explain clearly</button>
          <button type="button" class="prompt-chip" @click="aiPrompt = 'Find potential issues in this content.'">Find issues</button>
        </div>
        <div class="ai-composer">
          <textarea class="ai-prompt-field" x-model="aiPrompt" @keydown.enter.ctrl.prevent="sendAI" @keydown.enter.meta.prevent="sendAI" placeholder="Ask the local model..." rows="3"></textarea>
          <button type="button" class="run-button ai-send-button" :disabled="!aiPrompt.trim() || aiBusy" @click="sendAI"><span x-text="aiBusy ? 'Working...' : 'Send prompt'"></span><span class="send-key">Ctrl + Enter</span></button>
        </div>
      </section>

      <section class="editor-grid" x-show="activeTool !== 'ai'" x-cloak>
        <div class="editor-panel">
          <div class="panel-header"><span>Input</span><span class="panel-meta" x-text="source.length + ' chars'"></span></div>
          <textarea id="` + InputID + `" class="tool-input-field" data-role="tool-input" x-model="source" spellcheck="false" placeholder="Paste or type text here..."></textarea>
        </div>
        <div class="editor-panel result-panel">
          <div class="panel-header"><span>Output</span><span class="panel-meta" x-text="status"></span></div>
          <pre id="` + OutputID + `" class="output-area tool-output-field" data-role="tool-output" x-text="result || 'Your processed output will appear here.'"></pre>
        </div>
      </section>

      <div class="action-row" x-show="activeTool !== 'ai'" x-cloak>
        <div class="run-context"><span class="ready-dot"></span><span id="` + StatusID + `" class="tool-status" data-role="status" x-text="status"></span></div>
        <button id="` + RunButtonID + `" type="button" class="run-button tool-run-button" data-role="run" @click="requestRun">Run processor</button>
      </div>

      <footer class="workspace-footer">
        <span>Tool <strong id="` + ActiveToolID + `" class="tool-active-name" data-role="active-tool" x-text="activeTool.toUpperCase()"></strong></span>
        <span>Run <strong id="` + RunCountID + `" class="tool-run-count" data-role="run-count" x-text="String(runCount).padStart(2, '0')"></strong></span>
        <span class="footer-spacer"></span>
        <span>Local workspace</span>
      </footer>
    </main>
  </div>
</div>`

const appStyle = `
[x-cloak] { display: none !important; }
#toolbox-app { min-height: 100vh; }
.toolbox-shell { --ink: #17212b; --muted: #687482; --line: #dfe5e9; --panel: #f7f9fa; --accent: #176b63; --accent-soft: #e5f1ef; min-height: 100vh; background: #fbfcfc; color: var(--ink); font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }
html, body { margin: 0; min-height: 100%; background: #fbfcfc; }
.toolbox-header { height: 76px; display: flex; align-items: center; justify-content: space-between; padding: 0 42px; border-bottom: 1px solid var(--line); background: #fff; }
.brand-lockup, .header-meta, .local-status, .tool-nav-item, .workspace-heading, .action-row, .workspace-footer, .panel-header, .check-control { display: flex; align-items: center; }
.brand-lockup { gap: 12px; }.brand-mark { display: grid; place-items: center; width: 34px; height: 34px; background: var(--ink); color: #fff; font-size: 11px; font-weight: 800; letter-spacing: .08em; }.eyebrow, .section-kicker, .sidebar-heading, .note-label { color: var(--muted); font-size: 10px; font-weight: 750; letter-spacing: .13em; }.brand-lockup h1 { margin: 2px 0 0; font-size: 18px; letter-spacing: -.02em; }.header-meta { gap: 22px; color: var(--muted); font-size: 12px; }.local-status { gap: 7px; color: var(--ink); font-weight: 650; }.status-dot, .ready-dot { width: 7px; height: 7px; border-radius: 50%; background: #2d9a73; }.version-label { border-left: 1px solid var(--line); padding-left: 22px; }
.toolbox-layout { display: grid; grid-template-columns: 220px minmax(0, 1fr); min-height: calc(100vh - 76px); }.toolbox-sidebar { display: flex; flex-direction: column; padding: 32px 18px; border-right: 1px solid var(--line); background: #f3f6f7; }.sidebar-heading { padding: 0 14px 12px; }.tool-nav { display: grid; gap: 3px; }.tool-nav-item { width: 100%; min-width: 0; box-sizing: border-box; gap: 11px; border: 0; padding: 11px 14px; background: transparent; color: #53606d; text-align: left; font: inherit; font-size: 13px; cursor: pointer; }.tool-nav-item:hover { background: #e8edef; color: var(--ink); }.tool-nav-item.is-active { background: #fff; color: var(--accent); box-shadow: inset 3px 0 0 var(--accent); font-weight: 700; }.tool-icon { width: 25px; color: #8a969e; font-size: 11px; font-weight: 800; }.is-active .tool-icon { color: var(--accent); }.nav-arrow { margin-left: auto; color: #a0aab1; }.sidebar-note { margin-top: auto; padding: 16px 14px; border-top: 1px solid var(--line); }.sidebar-note p { margin: 8px 0 0; color: var(--muted); font-size: 11px; line-height: 1.6; }
.runtime-row { display: flex; justify-content: space-between; margin-top: 10px; color: var(--muted); font-size: 11px; }.runtime-row strong { color: var(--ink); font-weight: 650; }
.toolbox-main { width: min(1120px, calc(100% - 72px)); margin: 0 auto; padding: 46px 0 24px; }.workspace-heading { justify-content: space-between; margin-bottom: 22px; }.workspace-heading h2 { margin: 6px 0 0; font-size: 27px; letter-spacing: -.04em; }.quiet-button { border: 1px solid var(--line); padding: 8px 12px; background: #fff; color: var(--muted); font: inherit; font-size: 12px; cursor: pointer; }.quiet-button:hover { border-color: #b8c4ca; color: var(--ink); }.control-strip { min-height: 48px; display: flex; align-items: center; gap: 14px; margin-bottom: 14px; padding: 0 14px; border: 1px solid var(--line); background: #fff; }.field-label, .control-hint, .check-control { color: var(--muted); font-size: 12px; }.compact-select { border: 1px solid var(--line); padding: 6px 28px 6px 8px; background: #fff; color: var(--ink); font: inherit; font-size: 12px; }.check-control { gap: 7px; cursor: pointer; }.check-control input { accent-color: var(--accent); }.control-hint { margin-left: auto; }.mode-toggle { display: flex; border: 1px solid var(--line); }.mode-toggle button { border: 0; padding: 6px 11px; background: #fff; color: var(--muted); font: inherit; font-size: 12px; cursor: pointer; }.mode-toggle button + button { border-left: 1px solid var(--line); }.mode-toggle .is-selected { background: var(--accent-soft); color: var(--accent); font-weight: 700; }
.editor-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }.editor-panel { min-width: 0; border: 1px solid var(--line); background: #fff; }.panel-header { justify-content: space-between; height: 42px; padding: 0 14px; border-bottom: 1px solid var(--line); font-size: 12px; font-weight: 750; }.panel-meta { color: var(--muted); font-size: 11px; font-weight: 500; }.editor-panel textarea, .output-area { display: block; width: 100%; min-height: 390px; box-sizing: border-box; border: 0; padding: 16px; background: #fff; color: var(--ink); font: 13px/1.65 "SFMono-Regular", Consolas, "Liberation Mono", monospace; resize: vertical; outline: 0; }.editor-panel textarea:focus { box-shadow: inset 0 0 0 2px var(--accent); }.editor-panel textarea::placeholder { color: #a6b0b6; }.output-area { margin: 0; overflow: auto; white-space: pre-wrap; word-break: break-word; background: var(--panel); color: #56636d; }.action-row { justify-content: space-between; padding: 18px 0 20px; }.run-context { display: flex; align-items: center; gap: 8px; color: var(--muted); font-size: 12px; }.run-button { border: 0; padding: 11px 14px; background: var(--accent); color: #fff; font: inherit; font-size: 12px; font-weight: 750; cursor: pointer; }.run-button:hover { background: #11574f; }.run-button span { margin-left: 12px; color: #bfe2dc; font-size: 10px; font-weight: 550; }.workspace-footer { gap: 18px; border-top: 1px solid var(--line); padding-top: 14px; color: #89949c; font-size: 10px; letter-spacing: .03em; }.workspace-footer strong { color: var(--muted); }.footer-spacer { flex: 1; }
.ai-workspace { display: grid; gap: 14px; }.ai-toolbar { display: flex; align-items: flex-end; justify-content: space-between; min-height: 64px; padding: 12px 14px; border: 1px solid var(--line); background: #fff; }.ai-toolbar .field-label { display: block; margin-bottom: 7px; }.ai-runtime { display: flex; align-items: center; gap: 7px; color: var(--muted); font-size: 12px; }.ai-runtime small { border-left: 1px solid var(--line); padding-left: 10px; color: #9aa5ab; font-size: 10px; }.ai-thread { min-height: 390px; max-height: 54vh; overflow-y: auto; display: flex; flex-direction: column; gap: 16px; padding: 22px; border: 1px solid var(--line); background: var(--panel); }.ai-message { max-width: min(760px, 82%); }.ai-message.is-user { align-self: flex-end; }.message-role { margin-bottom: 6px; color: var(--muted); font-size: 10px; font-weight: 750; letter-spacing: .1em; text-transform: uppercase; }.message-copy { padding: 12px 14px; border: 1px solid var(--line); background: #fff; color: var(--ink); font-size: 13px; line-height: 1.6; white-space: pre-wrap; }.is-user .message-copy { border-color: var(--accent); background: var(--accent); color: #fff; }.is-user .message-role { text-align: right; }.ai-typing { display: flex; align-items: center; gap: 4px; color: var(--muted); font-size: 11px; }.ai-typing span { width: 5px; height: 5px; border-radius: 50%; background: var(--accent); animation: ai-pulse 1s infinite ease-in-out; }.ai-typing span:nth-child(2) { animation-delay: .15s; }.ai-typing span:nth-child(3) { animation-delay: .3s; }.ai-typing em { margin-left: 6px; font-style: normal; }.prompt-chips { display: flex; flex-wrap: wrap; gap: 8px; }.prompt-chip { border: 1px solid var(--line); padding: 8px 11px; background: #fff; color: var(--muted); font: inherit; font-size: 11px; cursor: pointer; }.prompt-chip:hover { border-color: #b8c4ca; color: var(--ink); }.ai-composer { display: grid; grid-template-columns: 1fr auto; gap: 10px; align-items: stretch; }.ai-prompt-field { width: 100%; box-sizing: border-box; min-height: 78px; border: 1px solid var(--line); padding: 13px 14px; background: #fff; color: var(--ink); font: 13px/1.55 "SFMono-Regular", Consolas, "Liberation Mono", monospace; resize: vertical; outline: 0; }.ai-prompt-field:focus { border-color: var(--accent); box-shadow: inset 0 0 0 1px var(--accent); }.ai-prompt-field::placeholder { color: #a6b0b6; }.ai-send-button { min-width: 142px; align-self: stretch; }.ai-send-button:disabled { background: #aab9b7; cursor: not-allowed; }.send-key { display: block; margin-top: 8px; }
.ai-toolbar .compact-select { width: min(620px, 62vw); max-width: 100%; }
@keyframes ai-pulse { 0%, 80%, 100% { opacity: .3; transform: scale(.8); } 40% { opacity: 1; transform: scale(1); } }
@media (max-width: 760px) { .toolbox-header { height: auto; padding: 18px 20px; align-items: flex-start; }.header-meta { display: none; }.toolbox-layout { display: block; }.toolbox-sidebar { padding: 16px 12px; border-right: 0; border-bottom: 1px solid var(--line); }.sidebar-heading, .sidebar-note { display: none; }.tool-nav { grid-template-columns: repeat(4, 1fr); }.tool-nav-item { justify-content: center; padding: 10px 6px; }.tool-nav-item .nav-arrow { display: none; }.toolbox-main { width: auto; padding: 28px 16px; }.workspace-heading h2 { font-size: 23px; }.editor-grid { grid-template-columns: 1fr; }.editor-panel textarea, .output-area { min-height: 250px; }.control-hint { display: none; }.workspace-footer { flex-wrap: wrap; gap: 10px; }.footer-spacer { display: none; }.ai-toolbar { align-items: flex-start; gap: 14px; flex-direction: column; }.ai-thread { min-height: 300px; padding: 16px; }.ai-message { max-width: 92%; }.ai-composer { grid-template-columns: 1fr; }.ai-send-button { min-height: 48px; }.send-key { display: inline; margin: 0 0 0 10px; } }
`

// Init injects the presentation layer. Processing is deliberately exposed as
// browser events so the WASM implementation can be added independently.
func Init(doc js.Value) {
	doc.Set("title", "Text Tools")

	style := doc.Call("createElement", "style")
	style.Set("id", "toolbox-style")
	style.Set("textContent", appStyle)
	doc.Get("head").Call("appendChild", style)

	root := doc.Call("createElement", "div")
	root.Set("id", AppID)
	root.Set("innerHTML", appMarkup)

	placeholder := doc.Call("getElementById", "output")
	if !placeholder.IsNull() && !placeholder.IsUndefined() {
		placeholder.Call("replaceWith", root)
		return
	}

	doc.Get("body").Call("appendChild", root)
}
