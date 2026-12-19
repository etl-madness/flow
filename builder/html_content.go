package builder

const IndexHTML = `
<!DOCTYPE html>
<html lang="en" class="h-full bg-slate-950 text-slate-100">
<head>
    <meta charset="UTF-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
    <title>Flow Pipeline Builder</title>
    <script src="https://unpkg.com/htmx.org@1.9.10" integrity="sha384-D1Kt99CQMDuVetoL1lrYwg5t+9QdHe7NLX/SoJYkXDFfX37iInKRy5xLSi8nO7UC" crossorigin="anonymous"></script>
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://cdn.jsdelivr.net/npm/sortablejs@1.15.2/Sortable.min.js" integrity="sha384-BSxuMLxX+FCbTdYec3TbXlnMGEEM2QXTFdtDaveen71o+jswm2J36+xFqp8k4VHM" crossorigin="anonymous"></script>
    <style>
        .custom-scrollbar::-webkit-scrollbar { width: 6px; height: 6px; }
        .custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
        .custom-scrollbar::-webkit-scrollbar-thumb { background: rgba(100, 116, 139, 0.4); border-radius: 3px; }
        .sortable-ghost { opacity: 0.4; background-color: #0284c7 !important; border: 2px dashed #38bdf8; }
        .resizing-active { user-select: none !important; cursor: col-resize !important; }

        /* Themes */
        html[data-theme="slate"] {
            --bg-body: #020617;
        }
        html[data-theme="midnight"] {
            --bg-body: #090d16;
            filter: hue-rotate(15deg) contrast(105%);
        }
        html[data-theme="nord"] {
            --bg-body: #2e3440;
            filter: hue-rotate(190deg) saturate(90%);
        }
        html[data-theme="emerald"] {
            --bg-body: #022c22;
            filter: hue-rotate(110deg) saturate(95%);
        }
        html[data-theme="amber"] {
            --bg-body: #1c1917;
            filter: hue-rotate(345deg) saturate(110%);
        }
        html[data-theme="cyberpunk"] {
            --bg-body: #180026;
            filter: hue-rotate(270deg) saturate(140%) contrast(110%);
        }
        html[data-theme="vscode-dark-plus"] {
            --bg-body: #1e1e1e;
            filter: contrast(1.05) saturate(1.08);
        }
        html[data-theme="vscode-light-plus"] {
            --bg-body: #f3f3f3;
            filter: contrast(0.98) saturate(0.75) brightness(1.08);
        }
        html[data-theme="vscode-monokai"] {
            --bg-body: #272822;
            filter: sepia(0.18) hue-rotate(15deg) saturate(1.3) contrast(1.08);
        }
        html[data-theme="vscode-dracula"] {
            --bg-body: #282a36;
            filter: hue-rotate(245deg) saturate(1.4) brightness(0.92);
        }
        html[data-theme="visual-studio-dark"] {
            --bg-body: #1e1e1e;
            filter: contrast(1.12) saturate(1.1) brightness(0.97);
        }
        html[data-theme="visual-studio-light"] {
            --bg-body: #edf3fb;
            filter: contrast(1.02) saturate(0.8) brightness(1.03);
        }
        html[data-theme="visual-studio-blue"] {
            --bg-body: #1d3354;
            filter: none;
        }
        html[data-theme="soft-white"] {
            --bg-body: #f8fafc;
            filter: none;
        }
        html[data-theme="light"] {
            filter: invert(93%) hue-rotate(180deg) contrast(95%);
        }

        html[data-theme="visual-studio-light"] body,
        html[data-theme="visual-studio-light"] .bg-slate-950,
        html[data-theme="visual-studio-light"] .bg-slate-900,
        html[data-theme="visual-studio-light"] .bg-slate-800,
        html[data-theme="visual-studio-light"] .bg-slate-700,
        html[data-theme="visual-studio-light"] .bg-slate-800\/70,
        html[data-theme="visual-studio-light"] .bg-slate-950\/60 {
            background-color: #edf3fb !important;
        }
        html[data-theme="visual-studio-light"] .border-slate-800,
        html[data-theme="visual-studio-light"] .border-slate-700,
        html[data-theme="visual-studio-light"] .border-slate-800\/80,
        html[data-theme="visual-studio-light"] .border-slate-800\/60 {
            border-color: #cfe0f3 !important;
        }
        html[data-theme="visual-studio-light"] .text-slate-200,
        html[data-theme="visual-studio-light"] .text-slate-300,
        html[data-theme="visual-studio-light"] .text-slate-400,
        html[data-theme="visual-studio-light"] .text-slate-500 {
            color: #1f2d3d !important;
        }
        html[data-theme="visual-studio-light"] .text-cyan-400,
        html[data-theme="visual-studio-light"] .text-blue-400,
        html[data-theme="visual-studio-light"] .text-blue-300 {
            color: #0d5ea7 !important;
        }

        html[data-theme="visual-studio-blue"],
        html[data-theme="visual-studio-blue"] body,
        html[data-theme="visual-studio-blue"] .bg-slate-950,
        html[data-theme="visual-studio-blue"] .bg-slate-900,
        html[data-theme="visual-studio-blue"] .bg-slate-800,
        html[data-theme="visual-studio-blue"] .bg-slate-700,
        html[data-theme="visual-studio-blue"] .bg-slate-800\/70,
        html[data-theme="visual-studio-blue"] .bg-slate-950\/60,
        html[data-theme="visual-studio-blue"] .bg-slate-900\/80,
        html[data-theme="visual-studio-blue"] .bg-slate-900\/70 {
            background-color: #1b2d48 !important;
        }
        html[data-theme="visual-studio-blue"] .bg-slate-800 {
            background-color: #2b446a !important;
        }
        html[data-theme="visual-studio-blue"] .bg-slate-700 {
            background-color: #3b5f8e !important;
        }
        html[data-theme="visual-studio-blue"] .border-slate-800,
        html[data-theme="visual-studio-blue"] .border-slate-700,
        html[data-theme="visual-studio-blue"] .border-slate-800\/80,
        html[data-theme="visual-studio-blue"] .border-slate-800\/60,
        html[data-theme="visual-studio-blue"] .border-slate-700\/60 {
            border-color: #4e729d !important;
        }
        html[data-theme="visual-studio-blue"] .text-slate-200,
        html[data-theme="visual-studio-blue"] .text-slate-300,
        html[data-theme="visual-studio-blue"] .text-slate-400,
        html[data-theme="visual-studio-blue"] .text-slate-500,
        html[data-theme="visual-studio-blue"] .text-white {
            color: #edf4ff !important;
        }
        html[data-theme="visual-studio-blue"] .text-slate-400 {
            color: #bdd3f3 !important;
        }
        html[data-theme="visual-studio-blue"] .text-cyan-400,
        html[data-theme="visual-studio-blue"] .text-blue-400,
        html[data-theme="visual-studio-blue"] .text-blue-300,
        html[data-theme="visual-studio-blue"] .text-blue-200 {
            color: #9ad0ff !important;
        }
        html[data-theme="visual-studio-blue"] .bg-blue-600,
        html[data-theme="visual-studio-blue"] .bg-blue-500,
        html[data-theme="visual-studio-blue"] .bg-blue-400 {
            background-color: #3c7dd9 !important;
        }
        html[data-theme="visual-studio-blue"] .bg-blue-600,
        html[data-theme="visual-studio-blue"] .bg-blue-500,
        html[data-theme="visual-studio-blue"] .bg-blue-400,
        html[data-theme="visual-studio-blue"] .text-blue-500 {
            color: #dfeeff !important;
        }

        /* Soft White Theme: Soft white background with blue and black primary colors */
        html[data-theme="soft-white"],
        html[data-theme="soft-white"] body {
            background-color: #f8fafc !important;
            color: #0f172a !important;
        }
        html[data-theme="soft-white"] .bg-slate-950 {
            background-color: #f8fafc !important;
        }
        html[data-theme="soft-white"] .bg-slate-900,
        html[data-theme="soft-white"] header,
        html[data-theme="soft-white"] aside {
            background-color: #ffffff !important;
        }
        html[data-theme="soft-white"] .node-card,
        html[data-theme="soft-white"] .component-card {
            background-color: #ffffff !important;
        }
        html[data-theme="soft-white"] .component-card:hover,
        html[data-theme="soft-white"] .node-card:hover {
            background-color: #f8fafc !important;
            border-color: #2563eb !important;
        }
        html[data-theme="soft-white"] .bg-slate-800,
        html[data-theme="soft-white"] .bg-slate-700,
        html[data-theme="soft-white"] .bg-slate-800\/70,
        html[data-theme="soft-white"] .bg-slate-950\/60,
        html[data-theme="soft-white"] .bg-slate-900\/70,
        html[data-theme="soft-white"] .bg-slate-900\/80 {
            background-color: #f1f5f9 !important;
        }
        html[data-theme="soft-white"] .bg-slate-800:hover,
        html[data-theme="soft-white"] .bg-slate-700:hover {
            background-color: #e2e8f0 !important;
        }
        html[data-theme="soft-white"] .border-slate-800,
        html[data-theme="soft-white"] .border-slate-700,
        html[data-theme="soft-white"] .border-slate-800\/80,
        html[data-theme="soft-white"] .border-slate-800\/60,
        html[data-theme="soft-white"] .border-slate-700\/60,
        html[data-theme="soft-white"] .border-slate-800\/70 {
            border-color: #cbd5e1 !important;
        }
        html[data-theme="soft-white"] .border-blue-900\/40 {
            border-color: #93c5fd !important;
        }
        html[data-theme="soft-white"] .text-slate-100,
        html[data-theme="soft-white"] .text-slate-200,
        html[data-theme="soft-white"] .text-slate-300,
        html[data-theme="soft-white"] .text-white,
        html[data-theme="soft-white"] h1,
        html[data-theme="soft-white"] h2,
        html[data-theme="soft-white"] h3 {
            color: #0f172a !important;
        }
        html[data-theme="soft-white"] .text-slate-400,
        html[data-theme="soft-white"] .text-slate-500 {
            color: #334155 !important;
        }
        html[data-theme="soft-white"] .text-cyan-400,
        html[data-theme="soft-white"] .text-cyan-300,
        html[data-theme="soft-white"] .text-blue-400,
        html[data-theme="soft-white"] .text-blue-300 {
            color: #1d4ed8 !important;
        }
        html[data-theme="soft-white"] .text-cyan-500 {
            color: #2563eb !important;
        }
        html[data-theme="soft-white"] .bg-blue-600,
        html[data-theme="soft-white"] .bg-blue-500 {
            background-color: #1d4ed8 !important;
            color: #ffffff !important;
        }
        html[data-theme="soft-white"] .bg-blue-600:hover,
        html[data-theme="soft-white"] .bg-blue-500:hover {
            background-color: #1e40af !important;
        }
        html[data-theme="soft-white"] input,
        html[data-theme="soft-white"] textarea,
        html[data-theme="soft-white"] select {
            background-color: #ffffff !important;
            color: #0f172a !important;
            border-color: #cbd5e1 !important;
        }
        html[data-theme="soft-white"] select option {
            background-color: #ffffff !important;
            color: #0f172a !important;
        }
        html[data-theme="soft-white"] #terminal-log {
            background-color: #ffffff !important;
            color: #0f172a !important;
            border: 1px solid #cbd5e1 !important;
        }
        html[data-theme="soft-white"] #live-xml-preview {
            color: #0f172a !important;
        }
        html[data-theme="soft-white"] .tab-btn.bg-blue-600 {
            background-color: #1d4ed8 !important;
            color: #ffffff !important;
        }
        html[data-theme="light"] img, html[data-theme="light"] video {
            filter: invert(100%) hue-rotate(180deg);
        }
    </style>
</head>
<body class="h-full flex flex-col font-sans select-none overflow-hidden">

    <header class="bg-slate-900 border-b border-slate-800 px-6 py-3 flex items-center justify-between shadow-md">
        <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-2">
                <img src="/flow-mascot.jpg" alt="FLOW mascot" class="h-8 w-8 rounded-md object-cover border border-slate-700 bg-slate-800 shadow-sm" />
                <div>
                    <h1 class="text-lg font-bold tracking-tight bg-gradient-to-r from-cyan-400 to-blue-500 bg-clip-text text-transparent">FLOW BUILDER</h1>
                    <p class="text-xs text-slate-400">Visual Pipeline Designer</p>
                </div>
            </div>
            <div class="h-6 w-px bg-slate-700 mx-2"></div>
            <div class="flex items-center space-x-2" id="script-selector-container">
                {{template "script_selector" .}}
            </div>
        </div>
        <div class="flex items-center bg-slate-800 p-1 rounded-lg border border-slate-700">
            <button onclick="switchTab('pipeline')" id="tab-btn-pipeline" class="tab-btn px-4 py-1.5 text-xs font-semibold rounded-md transition-colors bg-blue-600 text-white shadow">
                📜 Pipeline (scripts.xml)
            </button>
            <button onclick="switchTab('config')" id="tab-btn-config" class="tab-btn px-4 py-1.5 text-xs font-semibold rounded-md transition-colors text-slate-300 hover:text-white">
                ⚙️ Config Overrides
            </button>
            <button onclick="switchTab('options')" id="tab-btn-options" class="tab-btn px-4 py-1.5 text-xs font-semibold rounded-md transition-colors text-slate-300 hover:text-white">
                🎛️ CLI Options
            </button>
            <button onclick="switchTab('runner')" id="tab-btn-runner" class="tab-btn px-4 py-1.5 text-xs font-semibold rounded-md transition-colors text-slate-300 hover:text-white">
                🚀 Pipeline Runner
            </button>
            <button onclick="switchTab('logs')" id="tab-btn-logs" class="tab-btn px-4 py-1.5 text-xs font-semibold rounded-md transition-colors text-slate-300 hover:text-white">
                📋 Execution Logs
            </button>
            <button onclick="switchTab('settings')" id="tab-btn-settings" class="tab-btn px-4 py-1.5 text-xs font-semibold rounded-md transition-colors text-slate-300 hover:text-white">
                ⚙️ Settings
            </button>
        </div>
        <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-1.5 bg-slate-800 border border-slate-700 rounded-md px-2 py-1">
                <span class="text-xs text-slate-400">🎨</span>
                <label for="theme-selector" class="sr-only">Theme</label>
                <select id="theme-selector" onchange="setTheme(this.value)" class="bg-transparent text-xs text-slate-200 font-medium focus:outline-none cursor-pointer">
                    <option value="slate" class="bg-slate-900 text-slate-200">Slate (Default)</option>
                    <option value="midnight" class="bg-slate-900 text-slate-200">Midnight Blue</option>
                    <option value="nord" class="bg-slate-900 text-slate-200">Nord Frost</option>
                    <option value="emerald" class="bg-slate-900 text-slate-200">Emerald Matrix</option>
                    <option value="amber" class="bg-slate-900 text-slate-200">Warm Amber</option>
                    <option value="cyberpunk" class="bg-slate-900 text-slate-200">Cyberpunk Neon</option>
                    <option value="vscode-dark-plus" class="bg-slate-900 text-slate-200">VS Code Dark+</option>
                    <option value="vscode-light-plus" class="bg-slate-900 text-slate-200">VS Code Light+</option>
                    <option value="vscode-monokai" class="bg-slate-900 text-slate-200">VS Code Monokai</option>
                    <option value="vscode-dracula" class="bg-slate-900 text-slate-200">VS Code Dracula</option>
                    <option value="visual-studio-dark" class="bg-slate-900 text-slate-200">Visual Studio Dark</option>
                    <option value="visual-studio-light" class="bg-slate-900 text-slate-200">Visual Studio Light</option>
                    <option value="visual-studio-blue" class="bg-slate-900 text-slate-200">Visual Studio Blue</option>
                    <option value="soft-white" class="bg-slate-900 text-slate-200">Soft White (Blue & Black)</option>
                    <option value="light" class="bg-slate-900 text-slate-200">Clean Light</option>
                </select>
            </div>
            <button onclick="confirmPurgeDatabase()" class="px-2.5 py-1.5 text-xs font-semibold bg-rose-950/40 hover:bg-rose-900/60 text-rose-300 border border-rose-800/50 rounded-md transition-all flex items-center space-x-1 shadow-sm" title="Purge SQLite database and reset to factory defaults">
                <span>🧹 Purge DB</span>
            </button>
            <button onclick="downloadActiveXML()" class="px-3 py-1.5 text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded-md transition-all flex items-center space-x-1.5 shadow-sm">
                <span>⬇️ Download XML</span>
            </button>
            <button onclick="saveToFileOnDisk()" class="px-3.5 py-1.5 text-xs font-semibold bg-emerald-600 hover:bg-emerald-500 text-white rounded-md transition-all flex items-center space-x-1.5 shadow">
                <span>💾 Save to File</span>
            </button>
        </div>

    </header>
    <main class="flex-1 flex overflow-hidden">
        <div id="tab-pipeline" class="flex-1 flex w-full h-full">
            <aside class="w-80 bg-slate-900 border-r border-slate-800 flex flex-col">
                <div class="p-3 border-b border-slate-800">
                    <label for="component-filter" class="sr-only">Search components</label>
                    <input type="text" id="component-filter" oninput="filterComponents(this.value)" placeholder="Search components..." 
                           class="w-full bg-slate-950 border border-slate-700 rounded-md px-3 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500">
                </div>
                <div class="flex-1 overflow-y-auto custom-scrollbar p-3 space-y-4" id="component-palette">
                    {{range $cat := .Categories}}
                    <div class="component-category" data-category="{{$cat}}">
                        <h3 class="text-xs font-bold text-slate-400 uppercase tracking-wider mb-2 px-1">{{$cat}}</h3>
                        <div class="space-y-1.5">
                            {{range $.Components}}
                            {{if eq .Category $cat}}
                            <button type="button" class="component-card group w-full text-left bg-slate-950 hover:bg-slate-800 border border-slate-800 hover:border-slate-700 p-2.5 rounded-lg transition-all cursor-pointer shadow-sm focus-visible:ring-2 focus-visible:ring-blue-500"
                                 onclick="openAddNodeModal('{{.Type}}', '{{.Name}}', '{{.Section}}')"
                                 data-name="{{.Name}}" data-type="{{.Type}}" data-desc="{{.Description}}">
                                <span class="flex items-center justify-between mb-1">
                                    <span class="text-xs font-semibold text-slate-200 group-hover:text-cyan-400 transition-colors">&lt;{{.Tag}}&gt; {{.Name}}</span>
                                    <span class="text-[10px] uppercase font-mono px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">{{.Section}}</span>
                                </span>
                                <span class="block text-[11px] text-slate-400 line-clamp-2 leading-relaxed">{{.Description}}</span>
                            </button>
                            {{end}}
                            {{end}}
                        </div>
                    </div>
                    {{end}}
                </div>
            </aside>
            <section class="flex-1 flex flex-col bg-slate-950 overflow-hidden">
                <div class="bg-slate-900 border-b border-slate-800 px-6 py-2.5 flex items-center justify-between">
                    <div class="flex items-center space-x-2 text-xs" id="pipeline-sections-nav">
                        <span class="text-slate-400 font-medium mr-1">Pipeline Sections:</span>
                        <a href="#section-variables" id="nav-section-variables" onclick="navigateToSection('variables', event)" class="section-nav-link px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition">Variables</a>
                        <a href="#section-databases" id="nav-section-databases" onclick="navigateToSection('databases', event)" class="section-nav-link px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition">Databases</a>
                        <a href="#section-preflight" id="nav-section-preflight" onclick="navigateToSection('preflight', event)" class="section-nav-link px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition">Preflight</a>
                        <a href="#section-flow" id="nav-section-flow" onclick="navigateToSection('flow', event)" class="section-nav-link px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition">Main Flow</a>
                    </div>
                    <div class="text-xs text-slate-400">Drag cards or use ▲/▼ to re-order sequence</div>
                </div>
                <div class="flex-1 overflow-y-auto custom-scrollbar p-6 space-y-6 scroll-smooth" id="canvas-content"
                     hx-get="/api/canvas?script_id={{.ActiveScript.ID}}" hx-trigger="refreshCanvas from:body" hx-swap="innerHTML">
                    {{template "canvas_nodes" .}}
                </div>
            </section>
            <!-- Live XML Preview Resizer Splitter -->
            <button type="button" id="xml-preview-resizer" aria-label="Resize Live XML Preview" aria-controls="xml-preview-panel" aria-describedby="xml-preview-resize-help xml-preview-resize-value"
                 class="w-1.5 hover:w-2 bg-slate-800 hover:bg-cyan-500 active:bg-cyan-400 cursor-col-resize transition-all flex-shrink-0 relative group select-none z-10 focus-visible:outline focus-visible:outline-2 focus-visible:outline-blue-500"
                 title="Drag to resize; use arrow keys to adjust, Enter or Space to reset">
                <span class="absolute inset-y-0 -left-1.5 -right-1.5 cursor-col-resize"></span>
                <span class="absolute top-1/2 -translate-y-1/2 left-1/2 -translate-x-1/2 w-0.5 h-6 bg-slate-600 rounded group-hover:bg-cyan-200 transition-colors pointer-events-none"></span>
            </button>
            <span id="xml-preview-resize-help" class="sr-only">Use left and right arrow keys to resize, Home and End for minimum and maximum, or Enter or Space to reset.</span>
            <span id="xml-preview-resize-value" class="sr-only" aria-live="polite">Width: 384 pixels</span>

            <!-- Live XML Preview Panel -->
            <aside id="xml-preview-panel" class="bg-slate-900 border-l border-slate-800 flex flex-col flex-shrink-0 relative" style="width: 384px; min-width: 200px; max-width: calc(100vw - 360px);">
                <div class="p-3 border-b border-slate-800 flex items-center justify-between select-none">
                    <div class="flex items-center space-x-2 overflow-hidden">
                        <span id="xml-preview-title" class="text-xs font-bold text-slate-300 uppercase tracking-wider whitespace-nowrap">Live XML Preview</span>
                        <span id="xml-preview-width-label" class="text-[10px] text-slate-500 font-mono hidden">384px</span>
                    </div>
                    <div class="flex items-center space-x-1.5 flex-shrink-0">
                        <button onclick="resetXMLPreviewWidth()" id="xml-preview-reset-btn" title="Reset width (384px)" class="text-slate-400 hover:text-slate-200 text-xs px-1.5 py-0.5 rounded hover:bg-slate-800 transition">⟲</button>
                        <button onclick="toggleXMLPreviewCollapse()" id="xml-preview-toggle-btn" title="Collapse / Expand panel" class="text-slate-400 hover:text-slate-200 text-xs px-1.5 py-0.5 rounded hover:bg-slate-800 transition">▶</button>
                        <button onclick="copyXMLPreview()" id="xml-preview-copy-btn" class="text-xs text-cyan-400 hover:text-cyan-300 font-medium px-2 py-0.5 rounded hover:bg-slate-800 transition">📋 Copy</button>
                    </div>
                </div>
                <div id="xml-preview-content" class="flex-1 overflow-auto custom-scrollbar p-3 bg-slate-950">
                    <pre id="live-xml-preview" class="text-[11px] font-mono text-cyan-300/90 whitespace-pre leading-relaxed"></pre>
                </div>
            </aside>
        </div>
        <div id="tab-config" class="hidden flex-1 flex flex-col bg-slate-950 p-6 overflow-hidden">
            <div class="max-w-5xl w-full mx-auto flex-1 flex flex-col bg-slate-900 border border-slate-800 rounded-xl overflow-hidden shadow-2xl">
                <div class="px-6 py-4 border-b border-slate-800 flex items-center justify-between bg-slate-900/70">
                    <div>
                        <h2 class="text-base font-bold text-white">Configuration Overrides (CONFIG.xml)</h2>
                        <p class="text-xs text-slate-400">Environment variable & DB overrides loaded via the -config flag.</p>
                    </div>
                    <button onclick="saveConfigFile()" class="px-4 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded-md transition shadow">
                        Save Configuration
                    </button>
                </div>
                <div class="flex-1 p-4 bg-slate-950">
                    <label for="config-editor" class="sr-only">Configuration content</label>
                    <textarea id="config-editor" class="w-full h-full bg-slate-950 text-cyan-300 font-mono text-xs p-4 rounded border border-slate-800 focus:outline-none focus:border-blue-500 resize-none leading-relaxed custom-scrollbar">{{.DefaultConfigContent}}</textarea>
                </div>
            </div>
        </div>
        <div id="tab-options" class="hidden flex-1 flex flex-col bg-slate-950 p-6 overflow-hidden">
            <div class="max-w-5xl w-full mx-auto flex-1 flex flex-col bg-slate-900 border border-slate-800 rounded-xl overflow-hidden shadow-2xl">
                <div class="px-6 py-4 border-b border-slate-800 flex items-center justify-between bg-slate-900/70">
                    <div>
                        <h2 class="text-base font-bold text-white">CLI Options File (options.xml)</h2>
                        <p class="text-xs text-slate-400">CLI parameter defaults loaded via the -options flag.</p>
                    </div>
                    <button onclick="saveOptionsFile()" class="px-4 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded-md transition shadow">
                        Save Options
                    </button>
                </div>
                <div class="flex-1 p-4 bg-slate-950">
                    <label for="options-editor" class="sr-only">Options content</label>
                    <textarea id="options-editor" class="w-full h-full bg-slate-950 text-cyan-300 font-mono text-xs p-4 rounded border border-slate-800 focus:outline-none focus:border-blue-500 resize-none leading-relaxed custom-scrollbar">{{.DefaultOptionsContent}}</textarea>
                </div>
            </div>
        </div>
        <div id="tab-runner" class="hidden flex-1 flex flex-col bg-slate-950 p-6 overflow-hidden">
            <div class="max-w-6xl w-full mx-auto flex-1 flex flex-col bg-slate-900 border border-slate-800 rounded-xl overflow-hidden shadow-2xl">
                <div class="px-6 py-4 border-b border-slate-800 bg-slate-900/70 flex flex-col gap-3">
                    <div class="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 class="text-base font-bold text-white flex items-center space-x-2">
                                <span>🚀 Execute Pipeline</span>
                                <span id="runner-live-badge" class="text-[11px] font-normal px-2 py-0.5 rounded bg-blue-500/20 text-blue-300 border border-blue-500/30">Live Stream</span>
                            </h2>
                            <p class="text-xs text-slate-400">Select pipeline script, config, and options from the filesystem or execute active draft.</p>
                        </div>
                        <div class="flex items-center space-x-3">
                            <div class="bg-slate-950 border border-slate-800 rounded-lg p-0.5 flex items-center space-x-1">
                                <button type="button" onclick="setRunnerSource('file')" id="source-btn-file" class="px-3 py-1 text-xs font-semibold rounded-md transition-colors bg-blue-600 text-white shadow">
                                    📁 Filesystem Script
                                </button>
                                <button type="button" onclick="setRunnerSource('builder')" id="source-btn-builder" class="px-3 py-1 text-xs font-semibold rounded-md transition-colors text-slate-400 hover:text-white">
                                    🎨 Builder Draft
                                </button>
                            </div>
                            <button onclick="startPipelineExecution(true)" id="preflight-btn" title="Execute preflight validation nodes only (-preflight)" class="px-3.5 py-2 text-xs font-bold bg-amber-600 hover:bg-amber-500 text-white rounded-lg transition shadow flex items-center space-x-1.5 cursor-pointer">
                                <span>⚡ Run Preflight</span>
                            </button>
                            <button onclick="startPipelineExecution()" id="execute-btn" class="px-5 py-2 text-xs font-bold bg-emerald-600 hover:bg-emerald-500 text-white rounded-lg transition shadow flex items-center space-x-1.5 cursor-pointer">
                                <span>▶ Run Execution</span>
                            </button>
                        </div>
                    </div>
                    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3 pt-1">
                        <div class="flex flex-col space-y-1">
                            <div class="flex items-center justify-between">
                                <label for="runner-script-file" class="text-[11px] font-semibold text-slate-300">📜 Pipeline Script (<span class="text-amber-400">*</span>)</label>
                                <span id="runner-source-label" class="text-[10px] text-cyan-400 font-mono">source: filesystem</span>
                            </div>
                            <div class="flex items-center">
                                <input type="text" id="runner-script-file" list="quick-xml-files" value="scripts.xml" placeholder="scripts.xml" class="bg-slate-950 border border-slate-700 rounded-l px-2.5 py-1.5 text-xs text-slate-200 w-full focus:outline-none focus:border-blue-500 font-mono">
                                <button type="button" onclick="openFileBrowser('runner-script-file', '.xml')" title="Browse filesystem for script XML" class="bg-slate-800 hover:bg-slate-700 text-slate-200 border-y border-r border-slate-700 rounded-r px-2.5 py-1.5 text-xs font-medium transition flex items-center space-x-1 whitespace-nowrap cursor-pointer">
                                    <span>📁 Browse</span>
                                </button>
                            </div>
                        </div>
                        <div class="flex flex-col space-y-1">
                            <div class="flex items-center justify-between">
                                <label for="runner-config-file" class="text-[11px] font-semibold text-slate-300">⚙️ Config Overrides (optional)</label>
                                <span class="text-[10px] text-slate-500 font-mono">-config</span>
                            </div>
                            <div class="flex items-center">
                                <input type="text" id="runner-config-file" list="quick-xml-files" value="" placeholder="CONFIG.xml (optional)" class="bg-slate-950 border border-slate-700 rounded-l px-2.5 py-1.5 text-xs text-slate-200 w-full focus:outline-none focus:border-blue-500 font-mono">
                                <button type="button" onclick="document.getElementById('runner-config-file').value=''" title="Clear config file" class="bg-slate-900 hover:bg-slate-800 text-slate-400 hover:text-slate-200 border-y border-slate-700 px-2 py-1.5 text-xs transition cursor-pointer">✕</button>
                                <button type="button" onclick="openFileBrowser('runner-config-file', '.xml')" title="Browse filesystem for CONFIG.xml" class="bg-slate-800 hover:bg-slate-700 text-slate-200 border-y border-r border-slate-700 rounded-r px-2.5 py-1.5 text-xs font-medium transition flex items-center space-x-1 whitespace-nowrap cursor-pointer">
                                    <span>📁 Browse</span>
                                </button>
                            </div>
                        </div>
                        <div class="flex flex-col space-y-1">
                            <div class="flex items-center justify-between">
                                <label for="runner-options-file" class="text-[11px] font-semibold text-slate-300">🎛️ CLI Options (optional)</label>
                                <span class="text-[10px] text-slate-500 font-mono">-options</span>
                            </div>
                            <div class="flex items-center">
                                <input type="text" id="runner-options-file" list="quick-xml-files" value="" placeholder="options.xml (optional)" class="bg-slate-950 border border-slate-700 rounded-l px-2.5 py-1.5 text-xs text-slate-200 w-full focus:outline-none focus:border-blue-500 font-mono">
                                <button type="button" onclick="document.getElementById('runner-options-file').value=''; syncScriptWithOptionsSelection(); updateOptionsFileUI();" title="Clear options file" class="bg-slate-900 hover:bg-slate-800 text-slate-400 hover:text-slate-200 border-y border-slate-700 px-2 py-1.5 text-xs transition cursor-pointer">✕</button>
                                <button type="button" onclick="openFileBrowser('runner-options-file', '.xml')" title="Browse filesystem for options.xml" class="bg-slate-800 hover:bg-slate-700 text-slate-200 border-y border-r border-slate-700 rounded-r px-2.5 py-1.5 text-xs font-medium transition flex items-center space-x-1 whitespace-nowrap cursor-pointer">
                                    <span>📁 Browse</span>
                                </button>
                            </div>
                        </div>
                        <div class="flex flex-col space-y-1" id="runner-format-group">
                            <div class="flex items-center justify-between">
                                <label for="runner-format" class="text-[11px] font-semibold text-slate-300">📊 Output Format</label>
                                <span id="runner-format-badge" class="text-[10px] text-cyan-400 font-mono">-format</span>
                            </div>
                            <div class="flex items-center">
                                <select id="runner-format" class="bg-slate-950 border border-slate-700 rounded px-2.5 py-1.5 text-xs text-slate-200 w-full focus:outline-none focus:border-blue-500 font-mono cursor-pointer transition disabled:opacity-50 disabled:bg-slate-900 disabled:cursor-not-allowed disabled:text-slate-500">
                                    <option value="stream" selected>stream (Live Event Stream)</option>
                                    <option value="csv">csv (Comma-Separated)</option>
                                    <option value="json">json (Compact JSON)</option>
                                    <option value="jsonpretty">jsonpretty (Formatted JSON)</option>
                                    <option value="text">text (Plain Text)</option>
                                    <option value="markdown">markdown (Markdown Table)</option>
                                </select>
                            </div>
                            <span id="runner-format-hint" class="text-[10px] text-slate-500 truncate" title="Format option applied when no options file is loaded">Select format (no options file)</span>
                        </div>
                    </div>
                    <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/60 mt-1 text-xs">
                        <div class="flex flex-wrap items-center gap-3">
                            <label class="flex items-center space-x-2 cursor-pointer select-none text-slate-300 hover:text-white bg-slate-950 border border-slate-800 hover:border-slate-700 px-2.5 py-1 rounded" title="Execute preflight validation checks only without executing the main flow">
                                <input type="checkbox" id="runner-preflight" onchange="updatePreflightUI(this.checked)" class="rounded bg-slate-900 border-slate-700 text-amber-500 cursor-pointer">
                                <span class="font-medium flex items-center space-x-1.5">
                                    <span class="text-amber-400">⚡ Preflight Only</span>
                                    <span class="text-[10px] text-slate-500 font-mono">(-preflight)</span>
                                </span>
                            </label>
                            <label class="flex items-center space-x-2 cursor-pointer select-none text-slate-300 hover:text-white bg-slate-950 border border-slate-800 hover:border-slate-700 px-2.5 py-1 rounded" title="When logging to a database (log_db), persist each node's execution output to the node_output column on node.finished events">
                                <input type="checkbox" id="runner-node-output" class="rounded bg-slate-900 border-slate-700 text-cyan-500 cursor-pointer">
                                <span class="font-medium flex items-center space-x-1.5">
                                    <span class="text-cyan-400">📝 Log Node Output to DB</span>
                                    <span class="text-[10px] text-slate-500 font-mono">(-node-output)</span>
                                </span>
                            </label>
                        </div>
                        <button type="button" onclick="openDocModal('preflight')" class="text-[11px] text-amber-400 hover:text-amber-300 underline underline-offset-2 font-medium cursor-pointer flex items-center space-x-1" title="View preflight setup, validation gates, and execution options from docs/preflight.md">
                            <span>🛫 Preflight Guide</span>
                        </button>
                    </div>
                </div>
                <datalist id="quick-xml-files"></datalist>
                <div class="flex-1 flex flex-col overflow-hidden p-4 bg-slate-950 space-y-4">
                    <div id="execution-status-bar" class="px-4 py-2.5 bg-slate-900 border border-slate-800 rounded-lg flex items-center justify-between text-xs">
                        <div class="flex items-center space-x-2">
                            <span id="status-indicator" class="h-2.5 w-2.5 rounded-full bg-slate-500"></span>
                            <span id="status-text" class="font-medium text-slate-300">Ready to execute</span>
                        </div>
                        <div id="status-timer" class="text-slate-400 font-mono text-xs">00:00.000</div>
                    </div>
                    <div class="h-48 overflow-y-auto custom-scrollbar border border-slate-800 rounded-lg bg-slate-900/40">
                        <table class="w-full text-left text-xs text-slate-300">
                            <thead class="bg-slate-900 text-slate-400 border-b border-slate-800 sticky top-0 uppercase text-[10px]">
                                <tr>
                                    <th class="p-2.5">Step / Node ID</th>
                                    <th class="p-2.5">Kind</th>
                                    <th class="p-2.5">Status</th>
                                    <th class="p-2.5">Return Code</th>
                                    <th class="p-2.5">Duration</th>
                                    <th class="p-2.5">Output Summary</th>
                                </tr>
                            </thead>
                            <tbody id="execution-results-body" class="divide-y divide-slate-800/60 font-mono text-[11px]">
                                <tr>
                                    <td colspan="6" class="p-4 text-center text-slate-500">No execution active. Click "Run Execution" to begin.</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                    <div class="flex-1 flex flex-col bg-slate-900 border border-slate-800 rounded-lg overflow-hidden">
                        <div class="px-3 py-1.5 bg-slate-900 border-b border-slate-800 text-[11px] font-mono text-slate-400 flex items-center justify-between">
                            <span>Console Stream Logs</span>
                            <button onclick="document.getElementById('terminal-log').textContent=''" class="hover:text-slate-200">Clear</button>
                        </div>
                        <pre id="terminal-log" class="flex-1 p-3 overflow-y-auto custom-scrollbar text-[11px] font-mono text-emerald-400 whitespace-pre-wrap leading-relaxed select-text bg-black/50"></pre>
                    </div>
                </div>
            </div>
        </div>
        <div id="tab-logs" class="hidden flex-1 flex flex-col w-full h-full overflow-hidden p-6 space-y-4">
            <!-- Header bar -->
            <div class="flex flex-col md:flex-row md:items-center justify-between pb-4 border-b border-slate-800 gap-3 flex-shrink-0">
                <div>
                    <h2 class="text-lg font-bold text-white flex items-center space-x-2">
                        <span>📋 Execution Logs</span>
                        <span id="log-selected-db-badge" class="hidden px-2 py-0.5 text-[10px] font-semibold bg-blue-900/60 text-blue-300 rounded-full border border-blue-700/50"></span>
                    </h2>
                    <p class="text-xs text-slate-400 mt-1">
                        Select a saved database connection to search pipeline runs (<code class="text-cyan-400 font-mono">pipeline_runs</code>) and inspect step-level events (<code class="text-cyan-400 font-mono">pipeline_events</code>).
                    </p>
                </div>

                <div class="flex items-center space-x-3">
                    <!-- Database Dropdown -->
                    <div class="flex items-center space-x-2 bg-slate-900 border border-slate-800 rounded-lg px-3 py-1.5 shadow-sm">
                        <span class="text-xs text-slate-400 font-medium">🗄️ Database:</span>
                        <select id="log-db-select" aria-label="Database" onchange="onLogDatabaseChanged(this.value)" class="bg-transparent text-xs text-slate-200 font-semibold focus:outline-none cursor-pointer min-w-[170px]">
                            <option value="">Select a database...</option>
                        </select>
                    </div>

                    <!-- Refresh Button -->
                    <button type="button" onclick="refreshLogRuns()" id="log-refresh-btn" class="px-3 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded-lg transition shadow-sm flex items-center space-x-1.5 cursor-pointer" title="Refresh runs from database">
                        <span>🔄 Refresh</span>
                    </button>

                    <!-- Settings Button -->
                    <button type="button" onclick="switchTab('settings')" class="px-3 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 rounded-lg transition shadow-sm flex items-center space-x-1 cursor-pointer" title="Manage database connection profiles">
                        <span>⚙️ Settings</span>
                    </button>
                </div>
            </div>

            <!-- Main Logs Layout: 2 Panels (Left: Pipeline Runs, Right: Pipeline Events) -->
            <div class="flex-1 flex flex-col lg:flex-row gap-4 min-h-0 overflow-hidden">
                <!-- LEFT PANEL: Pipeline Runs -->
                <div class="lg:w-1/2 flex flex-col bg-slate-900 border border-slate-800 rounded-xl overflow-hidden shadow-lg">
                    <!-- Runs Header & Filters -->
                    <div class="p-3 bg-slate-950/70 border-b border-slate-800 space-y-2.5 flex-shrink-0">
                        <div class="flex items-center justify-between">
                            <span class="text-xs font-bold text-white flex items-center space-x-1.5">
                                <span>🏃 Pipeline Runs (<code class="text-cyan-400 font-mono text-[11px]">pipeline_runs</code>)</span>
                            </span>
                            <span id="log-runs-count-badge" class="px-2 py-0.5 text-[10px] font-semibold bg-slate-800 text-slate-300 rounded-full border border-slate-700">0 Runs</span>
                        </div>

                        <!-- Search and Status Filter Controls -->
                        <div class="flex items-center space-x-2">
                            <div class="relative flex-1">
                                <span class="absolute inset-y-0 left-0 pl-2.5 flex items-center pointer-events-none text-slate-400 text-xs">🔍</span>
                                <input type="text" id="log-runs-search" aria-label="Search pipeline runs" placeholder="Search Run ID, SPID, script, host, user, error..." oninput="filterLogRuns()" class="w-full pl-8 pr-3 py-1.5 bg-slate-900 border border-slate-700 rounded-md text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500 transition">
                            </div>
                            <select id="log-runs-status-filter" aria-label="Filter pipeline runs by status" onchange="filterLogRuns()" class="bg-slate-900 border border-slate-700 text-slate-300 text-xs rounded-md px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer">
                                <option value="all">All Statuses</option>
                                <option value="succeeded">Succeeded</option>
                                <option value="failed">Failed</option>
                            </select>
                        </div>
                    </div>

                    <!-- Runs Table Container -->
                    <div id="log-runs-container" class="flex-1 overflow-y-auto custom-scrollbar">
                        <table class="w-full text-left text-xs text-slate-300">
                            <thead class="sticky top-0 z-10 bg-slate-950 border-b border-slate-800 text-[10px] font-semibold text-slate-400 uppercase tracking-wider">
                                <tr>
                                    <th class="p-2.5">Status</th>
                                    <th class="p-2.5">Run ID</th>
                                    <th class="p-2.5">Pipeline / Script</th>
                                    <th class="p-2.5">Started At</th>
                                    <th class="p-2.5">Duration</th>
                                    <th class="p-2.5">SPID</th>
                                    <th class="p-2.5">User & Host</th>
                                </tr>
                            </thead>
                            <tbody id="log-runs-tbody" class="divide-y divide-slate-800/80">
                                <tr>
                                    <td colspan="7" class="p-8 text-center text-slate-500">Select a database above to load pipeline runs.</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>

                <!-- RIGHT PANEL: Pipeline Events & Details -->
                <div class="lg:w-1/2 flex flex-col bg-slate-900 border border-slate-800 rounded-xl overflow-hidden shadow-lg">
                    <!-- Events Header & Active Run Info -->
                    <div id="log-events-header" class="p-3 bg-slate-950/70 border-b border-slate-800 space-y-2 flex-shrink-0">
                        <div class="flex items-center justify-between">
                            <span class="text-xs font-bold text-white flex items-center space-x-1.5">
                                <span>⚡ Step Events (<code class="text-cyan-400 font-mono text-[11px]">pipeline_events</code>)</span>
                            </span>
                            <span id="log-events-count-badge" class="px-2 py-0.5 text-[10px] font-semibold bg-slate-800 text-slate-300 rounded-full border border-slate-700">0 Events</span>
                        </div>

                        <!-- Selected Run Summary Bar -->
                        <div id="log-active-run-summary" class="hidden text-xs bg-slate-900 border border-slate-800 rounded-lg p-2.5 space-y-1.5">
                            <div class="flex items-center justify-between">
                                <div class="flex items-center space-x-2">
                                    <span id="active-run-status-badge" class="px-2 py-0.5 text-[10px] font-bold rounded"></span>
                                    <span class="font-mono text-slate-200 text-xs font-semibold" id="active-run-id-display"></span>
                                </div>
                                <span class="text-[11px] text-slate-400" id="active-run-time-display"></span>
                            </div>
                            <div id="active-run-error-box" class="hidden text-[11px] text-rose-300 bg-rose-950/40 border border-rose-900/50 rounded p-1.5 font-mono"></div>
                            <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-slate-400 pt-1 border-t border-slate-800/80">
                                <span>SPID: <b id="active-run-spid-display" class="text-amber-400 font-mono font-bold">-</b></span>
                                <span>DB User: <b id="active-run-db-user-display" class="text-cyan-400 font-mono">-</b></span>
                                <span>Total Rows Read: <b id="sum-rows-read" class="text-cyan-400 font-mono">0</b></span>
                                <span>Written: <b id="sum-rows-written" class="text-emerald-400 font-mono">0</b></span>
                                <span>Affected: <b id="sum-rows-affected" class="text-purple-400 font-mono">0</b></span>
                            </div>
                        </div>
                    </div>

                    <!-- Events Table Container -->
                    <div id="log-events-container" class="flex-1 overflow-y-auto custom-scrollbar">
                        <table class="w-full text-left text-xs text-slate-300">
                            <thead class="sticky top-0 z-10 bg-slate-950 border-b border-slate-800 text-[10px] font-semibold text-slate-400 uppercase tracking-wider">
                                <tr>
                                    <th class="p-2.5">Seq</th>
                                    <th class="p-2.5">Time</th>
                                    <th class="p-2.5">Node ID</th>
                                    <th class="p-2.5">Kind</th>
                                    <th class="p-2.5">Type</th>
                                    <th class="p-2.5">Status</th>
                                    <th class="p-2.5 text-center">SPID</th>
                                    <th class="p-2.5 text-right">Rows</th>
                                    <th class="p-2.5 text-center">Details</th>
                                </tr>
                            </thead>
                            <tbody id="log-events-tbody" class="divide-y divide-slate-800/80">
                                <tr>
                                    <td colspan="9" class="p-8 text-center text-slate-500">Select a pipeline run on the left to inspect its events.</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>
        <div id="tab-settings" class="hidden flex-1 flex flex-col w-full h-full overflow-y-auto custom-scrollbar p-6 space-y-6">
            <!-- Header banner -->
            <div class="flex items-center justify-between pb-4 border-b border-slate-800">
                <div>
                    <h2 class="text-lg font-bold text-white flex items-center space-x-2">
                        <span>⚙️ Studio Settings</span>
                    </h2>
                    <p class="text-xs text-slate-400 mt-1">Configure saved database profiles for execution audit logging and manage local builder SQLite storage.</p>
                </div>
            </div>

            <!-- Database Connections Section -->
            <div class="bg-slate-900 border border-slate-800 rounded-xl p-5 shadow-lg space-y-4">
                <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                    <div>
                        <h3 class="text-sm font-bold text-white flex items-center space-x-2">
                            <span>🗄️ Database Connections</span>
                            <span id="saved-db-count-badge" class="px-2 py-0.5 text-[10px] font-semibold bg-blue-900/60 text-blue-300 rounded-full border border-blue-700/50">0 Saved</span>
                        </h3>
                        <p class="text-xs text-slate-400 mt-0.5">Database connections saved in SQLite for pipeline telemetry (<code class="text-cyan-400 font-mono">pipeline_runs</code>, <code class="text-cyan-400 font-mono">pipeline_events</code>) and pipeline execution.</p>
                    </div>
                    <div class="flex items-center space-x-2">
                        <button type="button" onclick="openDbDocsModal()" class="px-3 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-cyan-400 hover:text-cyan-300 border border-slate-700 rounded-md transition shadow flex items-center space-x-1.5 cursor-pointer" title="View documentation and connection string examples for all supported databases">
                            <span>📖 Connection Guide</span>
                        </button>
                        <button type="button" onclick="openAddDatabaseModal()" class="px-3.5 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded-md transition shadow flex items-center space-x-1.5 cursor-pointer">
                            <span>➕ Add Connection</span>
                        </button>
                    </div>
                </div>

                <!-- Database Connections Table / Empty State -->
                <div id="saved-databases-container" class="overflow-x-auto">
                    <table class="w-full text-left text-xs text-slate-300">
                        <thead>
                            <tr class="border-b border-slate-800 text-[11px] font-semibold text-slate-400 uppercase tracking-wider bg-slate-950/60">
                                <th class="p-3">Connection Name</th>
                                <th class="p-3">Driver</th>
                                <th class="p-3">Connection String (DSN)</th>
                                <th class="p-3">Description</th>
                                <th class="p-3 text-right">Actions</th>
                            </tr>
                        </thead>
                        <tbody id="saved-databases-tbody" class="divide-y divide-slate-800">
                            <tr>
                                <td colspan="5" class="p-6 text-center text-slate-500">Loading saved database connections...</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- SQLite Database Maintenance / Danger Zone -->
            <div class="bg-slate-900 border border-rose-900/40 rounded-xl p-5 shadow-lg space-y-4">
                <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                    <div>
                        <h3 class="text-sm font-bold text-rose-300 flex items-center space-x-2">
                            <span>⚠️ SQLite Storage Maintenance</span>
                            <span class="px-2 py-0.5 text-[10px] font-semibold bg-rose-950/80 text-rose-400 rounded-full border border-rose-800/60">Danger Zone</span>
                        </h3>
                        <p class="text-xs text-slate-400 mt-0.5">Reset the embedded visual builder SQLite database (<code class="text-slate-300 font-mono">flow_builder.db</code>) to initial factory defaults.</p>
                    </div>
                    <button type="button" onclick="confirmPurgeDatabase()" class="px-3.5 py-2 text-xs font-bold bg-rose-600 hover:bg-rose-500 text-white rounded-lg transition shadow flex items-center space-x-1.5 cursor-pointer">
                        <span>🧹 Purge SQLite Database</span>
                    </button>
                </div>
                <div class="p-4 bg-rose-950/20 border border-rose-900/30 rounded-lg text-xs text-slate-300 space-y-2">
                    <p class="font-medium text-rose-200">What happens when you purge the database?</p>
                    <ul class="list-disc list-inside space-y-1 text-slate-400 text-[11px]">
                        <li>All draft pipeline scripts and visual node trees are permanently cleared.</li>
                        <li>Config overrides (<code class="text-slate-300">CONFIG.xml</code>) and options files (<code class="text-slate-300">options.xml</code>) are reset to factory templates.</li>
                        <li>All saved database connection profiles are reset.</li>
                        <li>Auto-increment sequence counters are reset and a fresh default pipeline script is seeded.</li>
                    </ul>
                </div>
            </div>
        </div>
    </main>
    <div id="node-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[90vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div>
                    <h3 id="modal-title" class="text-sm font-bold text-white">Configure Component</h3>
                    <p id="modal-subtitle" class="text-xs text-slate-400"></p>
                </div>
                <div class="flex items-center space-x-2">
                    <button type="button" id="node-modal-guide-btn" onclick="" class="hidden px-2.5 py-1 text-xs font-medium bg-slate-800 hover:bg-slate-700 text-cyan-400 hover:text-cyan-300 border border-slate-700 rounded transition flex items-center space-x-1 cursor-pointer">
                        <span>📖 Guide</span>
                    </button>
                    <button type="button" onclick="closeNodeModal()" class="text-slate-400 hover:text-white text-lg leading-none px-1 cursor-pointer">&times;</button>
                </div>
            </div>
            <form id="node-form" onsubmit="submitNodeModal(event)" class="flex-1 overflow-y-auto custom-scrollbar space-y-3.5 pr-1">
                <input type="hidden" id="modal-node-id" name="node_id">
                <input type="hidden" id="modal-parent-node-id" name="parent_node_id">
                <input type="hidden" id="modal-node-type" name="node_type">
                <div class="space-y-1">
                    <label for="modal-node-section" class="text-xs font-medium text-slate-300">Target Section</label>
                    <select id="modal-node-section" name="section" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">
                        <option value="flow">4. Pipeline Flow (&lt;flow&gt; sequential steps)</option>
                        <option value="preflight">3. Preflight Checks (&lt;preflight&gt;)</option>
                        <option value="variables">1. Pipeline Variables (&lt;variables&gt;)</option>
                        <option value="databases">2. Database Connections (&lt;databases&gt;)</option>
                    </select>
                </div>
                <div id="modal-fields-container" class="space-y-3"></div>
                <div class="pt-2 border-t border-slate-800">
                    <div class="flex items-center justify-between mb-2">
                        <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Custom / Extra Attributes</span>
                        <button type="button" onclick="addCustomAttributeRow('', '', getAvailableAttributesForNode(window.currentNodeMeta || getCurrentNodeMeta()))" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium">＋ Add Attribute</button>
                    </div>
                    <div id="modal-custom-attrs" class="space-y-2"></div>
                </div>
                <div id="modal-content-container" class="hidden space-y-1.5">
                    <label for="modal-content-text" id="modal-content-label" class="block text-xs font-medium text-slate-300">Content / Script</label>
                    <textarea id="modal-content-text" name="content" rows="6" class="w-full bg-slate-950 border border-slate-700 rounded-md p-2.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500 custom-scrollbar"></textarea>
                </div>
                <div class="flex items-center justify-end space-x-2.5 pt-4 border-t border-slate-800">
                    <button type="button" onclick="closeNodeModal()" class="px-3.5 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition">Cancel</button>
                    <button type="submit" class="px-4 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded-md transition shadow">Save Component</button>
                </div>
            </form>
        </div>
    </div>
    <div id="new-script-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-md w-full p-6 shadow-2xl flex flex-col space-y-4">
            <h3 class="text-sm font-bold text-white">Create New Pipeline</h3>
            <form onsubmit="submitNewScript(event)" class="space-y-3">
                <div>
                    <label for="new-script-name" class="block text-xs text-slate-300 mb-1">Pipeline Name</label>
                    <input type="text" id="new-script-name" required class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500">
                </div>
                <div>
                    <label for="new-script-desc" class="block text-xs text-slate-300 mb-1">Description</label>
                    <input type="text" id="new-script-desc" class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500">
                </div>
                <div class="flex justify-end space-x-2 pt-2">
                    <button type="button" onclick="document.getElementById('new-script-modal').classList.add('hidden')" class="px-3 py-1.5 text-xs bg-slate-800 text-slate-300 rounded">Cancel</button>
                    <button type="submit" class="px-4 py-1.5 text-xs bg-blue-600 text-white rounded">Create</button>
                </div>
            </form>
        </div>
    </div>
    <div id="copy-pipeline-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-md w-full p-6 shadow-2xl flex flex-col space-y-4">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-2">
                    <span class="text-base">📋</span>
                    <h3 class="text-sm font-bold text-white">Duplicate Pipeline</h3>
                </div>
                <button onclick="document.getElementById('copy-pipeline-modal').classList.add('hidden')" class="text-slate-400 hover:text-white">&times;</button>
            </div>
            <form onsubmit="submitCopyScript(event)" class="space-y-3">
                <div>
                    <label for="copy-script-name" class="block text-xs text-slate-300 mb-1">New Pipeline Name</label>
                    <input type="text" id="copy-script-name" required class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500">
                </div>
                <p class="text-[11px] text-slate-400">All variables, databases, preflight gates, and flow steps will be copied into the new pipeline draft.</p>
                <div class="flex justify-end space-x-2 pt-2">
                    <button type="button" onclick="document.getElementById('copy-pipeline-modal').classList.add('hidden')" class="px-3 py-1.5 text-xs bg-slate-800 text-slate-300 rounded">Cancel</button>
                    <button type="submit" class="px-4 py-1.5 text-xs bg-blue-600 hover:bg-blue-500 text-white rounded font-semibold shadow">Create Copy</button>
                </div>
            </form>
        </div>
    </div>
    <div id="import-pipeline-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-lg w-full p-6 shadow-2xl flex flex-col space-y-4">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-2">
                    <span class="text-base">📁</span>
                    <h3 class="text-sm font-bold text-white">Import Pipeline from Filesystem</h3>
                </div>
                <button onclick="document.getElementById('import-pipeline-modal').classList.add('hidden')" class="text-slate-400 hover:text-white">&times;</button>
            </div>
            <form onsubmit="submitImportScript(event)" class="space-y-3">
                <div>
                    <label for="import-file-path" class="block text-xs text-slate-300 mb-1">Pipeline File (.xml)</label>
                    <div class="flex space-x-2">
                        <input type="text" id="import-file-path" list="quick-xml-files" placeholder="examples/check_two_tables_in_parallel_take_action.xml" required class="flex-1 bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500 font-mono">
                        <button type="button" onclick="browseForImportFile()" class="px-3 py-1.5 bg-slate-800 hover:bg-slate-700 border border-slate-700 text-slate-200 text-xs rounded transition flex items-center space-x-1">
                            <span>Browse...</span>
                        </button>
                    </div>
                </div>
                <div>
                    <label for="import-script-name" class="block text-xs text-slate-300 mb-1">Custom Pipeline Name (Optional)</label>
                    <input type="text" id="import-script-name" placeholder="Leave empty to use XML/file name" class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500">
                </div>
                <p class="text-[11px] text-slate-400">The XML file will be parsed and imported into SQLite as an editable visual draft with all variables, databases, and flow nodes.</p>
                <div class="flex justify-end space-x-2 pt-2">
                    <button type="button" onclick="document.getElementById('import-pipeline-modal').classList.add('hidden')" class="px-3 py-1.5 text-xs bg-slate-800 text-slate-300 rounded">Cancel</button>
                    <button type="submit" class="px-4 py-1.5 text-xs bg-cyan-600 hover:bg-cyan-500 text-white rounded font-semibold shadow">Import Pipeline</button>
                </div>
            </form>
        </div>
    </div>
    <div id="manage-pipelines-modal" class="hidden fixed inset-0 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-2xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[85vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-2">
                    <span class="text-xl">📑</span>
                    <div>
                        <h3 class="text-sm font-bold text-white">Manage Loaded Pipelines</h3>
                        <p class="text-xs text-slate-400">View, switch between, and delete pipelines stored in the builder.</p>
                    </div>
                </div>
                <button onclick="closeManagePipelinesModal()" class="text-slate-400 hover:text-white text-lg">&times;</button>
            </div>
            <div class="flex items-center justify-between px-1 text-xs text-slate-400">
                <span id="manage-pipelines-count">0 pipelines loaded</span>
                <div class="flex space-x-2">
                    <button type="button" onclick="closeManagePipelinesModal(); document.getElementById('new-script-modal').classList.remove('hidden')" class="px-2.5 py-1 text-[11px] bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded transition font-medium">＋ New</button>
                    <button type="button" onclick="closeManagePipelinesModal(); openImportScriptModal()" class="px-2.5 py-1 text-[11px] bg-slate-800 hover:bg-slate-700 text-cyan-400 border border-slate-700 rounded transition font-medium">📂 Import</button>
                </div>
            </div>
            <div class="flex-1 overflow-y-auto custom-scrollbar space-y-2 pr-1 min-h-[200px]" id="manage-pipelines-list">
            </div>
            <div class="flex items-center justify-end pt-3 border-t border-slate-800">
                <button type="button" onclick="closeManagePipelinesModal()" class="px-3.5 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition">Close</button>
            </div>
        </div>
    </div>
    <div id="delete-pipeline-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-rose-900/40 rounded-xl max-w-md w-full p-6 shadow-2xl flex flex-col space-y-4">
            <div class="flex items-center space-x-2 text-rose-400 border-b border-slate-800 pb-3">
                <span class="text-xl">⚠️</span>
                <h3 class="text-sm font-bold text-white">Delete Pipeline</h3>
            </div>
            <p class="text-xs text-slate-300">Are you sure you want to delete pipeline <span id="delete-pipeline-name" class="font-bold text-rose-400"></span>?</p>
            <p class="text-[11px] text-slate-400">All canvas nodes and configuration for this pipeline will be permanently removed from SQLite.</p>
            <div class="flex justify-end space-x-2 pt-2 border-t border-slate-800">
                <button type="button" onclick="document.getElementById('delete-pipeline-modal').classList.add('hidden')" class="px-3 py-1.5 text-xs bg-slate-800 text-slate-300 rounded">Cancel</button>
                <button type="button" onclick="submitDeleteScript()" class="px-4 py-1.5 text-xs bg-rose-600 hover:bg-rose-500 text-white font-semibold rounded shadow">Delete Pipeline</button>
            </div>
        </div>
    </div>
    <div id="purge-db-modal" class="hidden fixed inset-0 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-red-800 rounded-xl max-w-md w-full p-6 shadow-2xl flex flex-col space-y-4">
            <div class="flex items-center space-x-2 text-red-400 border-b border-slate-800 pb-3">
                <span class="text-xl">🧹</span>
                <h3 class="text-sm font-bold text-white">Purge SQLite Database</h3>
            </div>
            <div class="p-3 bg-red-950/30 border border-red-900/50 rounded-lg text-xs text-red-300 space-y-1">
                <p class="font-bold">⚠️ DANGER: Permanent Reset</p>
                <p>This will permanently erase ALL pipelines, canvas steps, config overrides, and CLI options drafts in the SQLite database.</p>
                <p>The database will be re-initialized with fresh factory default drafts.</p>
            </div>
            <p class="text-xs text-slate-300">Are you absolutely sure you want to proceed?</p>
            <div class="flex justify-end space-x-2 pt-2 border-t border-slate-800">
                <button type="button" onclick="document.getElementById('purge-db-modal').classList.add('hidden')" class="px-3 py-1.5 text-xs bg-slate-800 text-slate-300 rounded">Cancel</button>
                <button type="button" onclick="submitPurgeDatabase()" class="px-4 py-1.5 text-xs bg-red-600 hover:bg-red-500 text-white font-semibold rounded shadow">Yes, Purge Database</button>
            </div>
        </div>
    </div>
    <div id="database-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[90vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div>
                    <h3 id="database-modal-title" class="text-sm font-bold text-white">Add Database Connection</h3>
                    <p class="text-xs text-slate-400">Save connection profile in SQLite for audit logging and execution</p>
                </div>
                <div class="flex items-center space-x-2">
                    <button type="button" onclick="openDbDocsModal(document.getElementById('db-conn-driver').value)" class="px-2.5 py-1 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-cyan-400 hover:text-cyan-300 border border-slate-700 rounded transition flex items-center space-x-1 cursor-pointer" title="View database connection string examples and documentation">
                        <span>📖 Connection Guide</span>
                    </button>
                    <button onclick="closeDatabaseModal()" class="text-slate-400 hover:text-white text-lg cursor-pointer">&times;</button>
                </div>
            </div>
            <form id="database-form" onsubmit="submitDatabaseForm(event)" class="flex-1 overflow-y-auto custom-scrollbar space-y-3.5 pr-1">
                <input type="hidden" id="db-conn-id" name="id">
                <div class="space-y-1">
                    <label for="db-conn-name" class="text-xs font-medium text-slate-300">Connection Name (<span class="text-amber-400">*</span>)</label>
                    <input type="text" id="db-conn-name" name="name" required placeholder="e.g. log_db, analytics_db, local_sqlite" class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500 font-mono">
                </div>
                <div class="space-y-1">
                    <label for="db-conn-driver" class="text-xs font-medium text-slate-300">Driver (<span class="text-amber-400">*</span>)</label>
                    <select id="db-conn-driver" name="driver" onchange="updateDriverPlaceholder(this.value)" class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500">
                        <option value="postgres">PostgreSQL (postgres / postgresql)</option>
                        <option value="sqlserver">Microsoft SQL Server (sqlserver / mssql)</option>
                        <option value="azuresql">Azure SQL / Microsoft Entra (azuresql)</option>
                        <option value="mysql">MySQL / MariaDB (mysql)</option>
                        <option value="sqlite">SQLite (sqlite / sqlite3)</option>
                        <option value="oracle">Oracle Database (oracle / godror)</option>
                        <option value="hdfs">Hadoop HDFS RPC (hdfs)</option>
                        <option value="webhdfs">Hadoop WebHDFS / Knox (webhdfs)</option>
                        <option value="swebhdfs">Hadoop Secure WebHDFS (swebhdfs)</option>
                        <option value="httpfs">Hadoop HttpFS (httpfs)</option>
                        <option value="hive">Apache Hive / HiveServer2 (hive)</option>
                        <option value="hive2">Apache HiveServer2 Alias (hive2)</option>
                        <option value="impala">Apache Impala (impala)</option>
                        <option value="sparksql">Spark SQL Thrift Server (sparksql)</option>
                        <option value="trino">Trino SQL Engine (trino)</option>
                    </select>
                </div>
                <div class="space-y-1">
                    <div class="flex items-center justify-between">
                        <label for="db-conn-str" class="text-xs font-medium text-slate-300">Connection String / DSN (<span class="text-amber-400">*</span>)</label>
                        <div class="flex items-center space-x-3">
                            <button type="button" onclick="openDbDocsModal(document.getElementById('db-conn-driver').value)" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 flex items-center space-x-1 cursor-pointer" title="View documentation, connection string parameters, and real-world examples from database_connection_strings.md">
                                <span>📖 Connection String Guide</span>
                            </button>
                            <button type="button" onclick="testModalDatabaseConnection()" id="btn-modal-test-db" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium cursor-pointer">⚡ Test Ping</button>
                        </div>
                    </div>
                    <textarea id="db-conn-str" name="connection_string" rows="3" required placeholder="postgresql://username@localhost:5432/dbname?sslmode=disable" class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500 custom-scrollbar"></textarea>
                    <div class="flex items-center justify-between text-[10px] text-slate-400">
                        <span id="db-conn-hint">Example: postgresql://username@localhost:5432/dbname?sslmode=disable</span>
                        <a href="javascript:void(0)" onclick="openDbDocsModal(document.getElementById('db-conn-driver').value)" class="text-cyan-400/80 hover:text-cyan-300 hover:underline cursor-pointer" title="Open driver documentation and example connection strings">Driver Reference &amp; Syntax ↗</a>
                    </div>
                </div>
                <div id="db-test-result" class="hidden text-xs p-2.5 rounded border"></div>
                <div class="space-y-1">
                    <label for="db-conn-desc" class="text-xs font-medium text-slate-300">Description (optional)</label>
                    <input type="text" id="db-conn-desc" name="description" placeholder="e.g. Primary audit logging database for pipeline_runs" class="w-full bg-slate-950 border border-slate-700 rounded p-2 text-xs text-white focus:outline-none focus:border-blue-500">
                </div>
                <div class="grid grid-cols-2 gap-3 pt-2">
                    <div class="space-y-1">
                        <label for="db-conn-max-open" class="text-xs font-medium text-slate-300">Max Open Conns</label>
                        <input type="number" id="db-conn-max-open" name="max_open_conns" value="10" min="1" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">
                    </div>
                    <div class="space-y-1">
                        <label for="db-conn-max-idle" class="text-xs font-medium text-slate-300">Max Idle Conns</label>
                        <input type="number" id="db-conn-max-idle" name="max_idle_conns" value="5" min="1" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">
                    </div>
                </div>
                <div class="flex items-center justify-end space-x-2.5 pt-4 border-t border-slate-800">
                    <button type="button" onclick="closeDatabaseModal()" class="px-3.5 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition">Cancel</button>
                    <button type="submit" class="px-4 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded-md transition shadow">Save Connection</button>
                </div>
            </form>
        </div>
    </div>
    <!-- DATABASE CONNECTION STRINGS DOCS MODAL -->
    <div id="db-docs-modal" class="hidden fixed inset-0 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4 z-[75]">
        <button type="button" aria-label="Close database guide" onclick="closeDbDocsModal()" class="absolute inset-0 cursor-default"></button>
        <div class="relative bg-slate-900 border border-slate-800 rounded-xl max-w-5xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[92vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-3">
                    <span class="text-2xl">📖</span>
                    <div>
                        <h3 class="text-base font-bold text-white flex items-center space-x-2">
                            <span>Database Connection Strings Guide</span>
                            <span class="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">docs/database_connection_strings.md</span>
                        </h3>
                        <p class="text-xs text-slate-400">Supported drivers, URI/ADO.NET formats, SSL/TLS security modes, and real-world examples</p>
                    </div>
                </div>
                <div class="flex items-center space-x-2">
                    <button type="button" onclick="copyDbDocsRaw()" id="btn-copy-raw-docs" class="text-xs px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition cursor-pointer" title="Copy raw markdown to clipboard">📋 Copy Markdown</button>
                    <button onclick="closeDbDocsModal()" class="text-slate-400 hover:text-white text-xl leading-none px-2 py-1 cursor-pointer">&times;</button>
                </div>
            </div>

            <!-- Filter / Quick Navigation Bar -->
            <div class="flex flex-wrap items-center justify-between gap-2 bg-slate-950/70 p-2.5 rounded-lg border border-slate-800">
                <div class="flex items-center space-x-2 flex-1 min-w-[200px]">
                    <span class="text-xs text-slate-500">🔍</span>
                    <input type="text" id="db-docs-filter" aria-label="Search database documentation" oninput="filterDbDocs(this.value)" placeholder="Search drivers, parameters, examples (e.g. sqlserver, entra, sslmode, mars)..." class="w-full bg-transparent text-xs text-white placeholder-slate-500 focus:outline-none">
                    <button type="button" onclick="clearDbDocsFilter()" id="db-docs-clear-filter" class="hidden text-xs text-slate-500 hover:text-white px-1 cursor-pointer">&times;</button>
                </div>
                <div class="flex items-center space-x-1 text-[11px] overflow-x-auto custom-scrollbar">
                    <span class="text-slate-500 mr-1">Jump:</span>
                    <button type="button" onclick="jumpToDbSection('postgresql')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-blue-600 text-slate-300 hover:text-white transition cursor-pointer">Postgres</button>
                    <button type="button" onclick="jumpToDbSection('mysql')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-amber-600 text-slate-300 hover:text-white transition cursor-pointer">MySQL</button>
                    <button type="button" onclick="jumpToDbSection('sqlserver')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-red-600 text-slate-300 hover:text-white transition cursor-pointer">SQL Server</button>
                    <button type="button" onclick="jumpToDbSection('azuresql')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-cyan-600 text-slate-300 hover:text-white transition cursor-pointer">Azure / Entra</button>
                    <button type="button" onclick="jumpToDbSection('sqlite')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-emerald-600 text-slate-300 hover:text-white transition cursor-pointer">SQLite</button>
                    <button type="button" onclick="jumpToDbSection('oracle')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-orange-600 text-slate-300 hover:text-white transition cursor-pointer">Oracle</button>
                    <button type="button" onclick="jumpToDbSection('kv')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-purple-600 text-slate-300 hover:text-white transition cursor-pointer">KV Stores</button>
                    <button type="button" onclick="jumpToDbSection('hadoop')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-teal-600 text-slate-300 hover:text-white transition cursor-pointer">Hadoop</button>
                </div>
            </div>

            <!-- Rendered Docs Container -->
            <div id="db-docs-content" class="flex-1 overflow-y-auto custom-scrollbar bg-slate-950 p-4 rounded-lg border border-slate-800 text-xs text-slate-300 leading-relaxed space-y-4">
                <div id="db-docs-loading" class="flex items-center justify-center p-12 text-slate-400 space-x-2">
                    <span class="animate-spin text-base">⏳</span>
                    <span>Loading documentation...</span>
                </div>
                <div id="db-docs-body" class="hidden space-y-4"></div>
            </div>

            <div class="flex items-center justify-between pt-2 border-t border-slate-800">
                <span class="text-[11px] text-slate-500">Click any code block or copy button to copy connection string to clipboard</span>
                <button type="button" onclick="closeDbDocsModal()" class="px-4 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition cursor-pointer">Close</button>
            </div>
        </div>
    </div>
    <!-- HTTP CLIENT DOCS MODAL -->
    <div id="http-docs-modal" class="hidden fixed inset-0 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4 z-[75]">
        <button type="button" aria-label="Close HTTP guide" onclick="closeHttpDocsModal()" class="absolute inset-0 cursor-default"></button>
        <div class="relative bg-slate-900 border border-slate-800 rounded-xl max-w-5xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[92vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-3">
                    <span class="text-2xl">🌐</span>
                    <div>
                        <h3 class="text-base font-bold text-white flex items-center space-x-2">
                            <span>HTTP Client &amp; REST API Guide</span>
                            <span class="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">docs/http_client.md</span>
                        </h3>
                        <p class="text-xs text-slate-400">Request methods, headers, authentication, TLS/proxy tuning, and pipeline loop integration</p>
                    </div>
                </div>
                <div class="flex items-center space-x-2">
                    <button type="button" onclick="copyHttpDocsRaw()" id="btn-copy-raw-http-docs" class="text-xs px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition cursor-pointer" title="Copy raw markdown to clipboard">📋 Copy Markdown</button>
                    <button onclick="closeHttpDocsModal()" class="text-slate-400 hover:text-white text-xl leading-none px-2 py-1 cursor-pointer">&times;</button>
                </div>
            </div>

            <!-- Filter / Quick Navigation Bar -->
            <div class="flex flex-wrap items-center justify-between gap-2 bg-slate-950/70 p-2.5 rounded-lg border border-slate-800">
                <div class="flex items-center space-x-2 flex-1 min-w-[200px]">
                    <span class="text-xs text-slate-500">🔍</span>
                    <input type="text" id="http-docs-filter" aria-label="Search HTTP client documentation" oninput="filterHttpDocs(this.value)" placeholder="Search methods, headers, TLS, proxy, variables, examples..." class="w-full bg-transparent text-xs text-white placeholder-slate-500 focus:outline-none">
                    <button type="button" onclick="clearHttpDocsFilter()" id="http-docs-clear-filter" class="hidden text-xs text-slate-500 hover:text-white px-1 cursor-pointer">&times;</button>
                </div>
                <div class="flex items-center space-x-1 text-[11px] overflow-x-auto custom-scrollbar">
                    <span class="text-slate-500 mr-1">Jump:</span>
                    <button type="button" onclick="jumpToHttpSection('attributes')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-blue-600 text-slate-300 hover:text-white transition cursor-pointer">Attributes</button>
                    <button type="button" onclick="jumpToHttpSection('client')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-cyan-600 text-slate-300 hover:text-white transition cursor-pointer">Client Settings</button>
                    <button type="button" onclick="jumpToHttpSection('tls')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-emerald-600 text-slate-300 hover:text-white transition cursor-pointer">TLS &amp; Proxy</button>
                    <button type="button" onclick="jumpToHttpSection('payload')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-amber-600 text-slate-300 hover:text-white transition cursor-pointer">Payloads &amp; Vars</button>
                    <button type="button" onclick="jumpToHttpSection('loops')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-purple-600 text-slate-300 hover:text-white transition cursor-pointer">Loops &amp; Parallel</button>
                    <button type="button" onclick="jumpToHttpSection('examples')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-rose-600 text-slate-300 hover:text-white transition cursor-pointer">Examples</button>
                </div>
            </div>

            <!-- Rendered Docs Container -->
            <div id="http-docs-content" class="flex-1 overflow-y-auto custom-scrollbar bg-slate-950 p-4 rounded-lg border border-slate-800 text-xs text-slate-300 leading-relaxed space-y-4">
                <div id="http-docs-loading" class="flex items-center justify-center p-12 text-slate-400 space-x-2">
                    <span class="animate-spin text-base">⏳</span>
                    <span>Loading documentation...</span>
                </div>
                <div id="http-docs-body" class="hidden space-y-4"></div>
            </div>

            <div class="flex items-center justify-between pt-2 border-t border-slate-800">
                <span class="text-[11px] text-slate-500">Click any code block or copy button to copy snippet to clipboard, or &quot;⚡ Use Example&quot; to auto-fill</span>
                <button type="button" onclick="closeHttpDocsModal()" class="px-4 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition cursor-pointer">Close</button>
            </div>
        </div>
    </div>
    <!-- COMPONENT DOCS MODAL (assert, file_read, file_save, excel_read, excel_write, json_path, yaml_path, xml_xpath) -->
    <div id="component-docs-modal" class="hidden fixed inset-0 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4 z-[75]">
        <button type="button" aria-label="Close component guide" onclick="closeDocModal()" class="absolute inset-0 cursor-default"></button>
        <div class="relative bg-slate-900 border border-slate-800 rounded-xl max-w-5xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[92vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-3">
                    <span id="component-docs-icon" class="text-2xl">📖</span>
                    <div>
                        <h3 class="text-base font-bold text-white flex items-center space-x-2">
                            <span id="component-docs-title">Component Guide</span>
                            <span id="component-docs-file-badge" class="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">docs/assert.md</span>
                        </h3>
                        <p id="component-docs-desc" class="text-xs text-slate-400">Node specification, supported attributes, syntax rules, and complete pipeline examples</p>
                    </div>
                </div>
                <div class="flex items-center space-x-2">
                    <button type="button" onclick="copyComponentDocsRaw()" id="btn-copy-raw-component-docs" class="text-xs px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition cursor-pointer" title="Copy raw markdown to clipboard">📋 Copy Markdown</button>
                    <button onclick="closeDocModal()" class="text-slate-400 hover:text-white text-xl leading-none px-2 py-1 cursor-pointer">&times;</button>
                </div>
            </div>

            <!-- Filter / Quick Navigation Bar -->
            <div class="flex flex-wrap items-center justify-between gap-2 bg-slate-950/70 p-2.5 rounded-lg border border-slate-800">
                <div class="flex items-center space-x-2 flex-1 min-w-[200px]">
                    <span class="text-xs text-slate-500">🔍</span>
                    <input type="text" id="component-docs-filter" aria-label="Search component documentation" oninput="filterComponentDocs(this.value)" placeholder="Search attributes, syntax, variables, examples..." class="w-full bg-transparent text-xs text-white placeholder-slate-500 focus:outline-none">
                    <button type="button" onclick="clearComponentDocsFilter()" id="component-docs-clear-filter" class="hidden text-xs text-slate-500 hover:text-white px-1 cursor-pointer">&times;</button>
                </div>
                <div id="component-docs-nav-bar" class="flex items-center space-x-1 text-[11px] overflow-x-auto custom-scrollbar">
                    <span class="text-slate-500 mr-1">Jump:</span>
                    <button type="button" onclick="jumpToDocSection('attributes')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-blue-600 text-slate-300 hover:text-white transition cursor-pointer">Attributes</button>
                    <button type="button" onclick="jumpToDocSection('examples')" class="px-2 py-0.5 rounded bg-slate-800 hover:bg-emerald-600 text-slate-300 hover:text-white transition cursor-pointer">Examples</button>
                </div>
            </div>

            <!-- Rendered Docs Container -->
            <div id="component-docs-content" class="flex-1 overflow-y-auto custom-scrollbar bg-slate-950 p-4 rounded-lg border border-slate-800 text-xs text-slate-300 leading-relaxed space-y-4">
                <div id="component-docs-loading" class="flex items-center justify-center p-12 text-slate-400 space-x-2">
                    <span class="animate-spin text-base">⏳</span>
                    <span>Loading documentation...</span>
                </div>
                <div id="component-docs-body" class="hidden space-y-4"></div>
            </div>

            <div class="flex items-center justify-between pt-2 border-t border-slate-800">
                <span class="text-[11px] text-slate-500">Click any code block or copy button to copy snippet to clipboard, or &quot;⚡ Use Example&quot; to auto-fill</span>
                <button type="button" onclick="closeDocModal()" class="px-4 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition cursor-pointer">Close</button>
            </div>
        </div>
    </div>
    <!-- EVENT DETAIL MODAL -->
    <div id="event-detail-modal" class="hidden fixed inset-0 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-2xl w-full p-5 shadow-2xl flex flex-col space-y-4 max-h-[90vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div class="flex items-center space-x-2">
                    <span class="text-base">🔍</span>
                    <div>
                        <h3 class="text-sm font-bold text-white flex items-center space-x-2">
                            <span>Step Event Inspector</span>
                            <span id="event-detail-seq" class="px-2 py-0.5 text-[10px] font-mono bg-blue-900/60 text-blue-300 rounded border border-blue-700/50">Seq #0</span>
                        </h3>
                        <p class="text-xs text-slate-400">Detailed metadata and telemetry for step execution.</p>
                    </div>
                </div>
                <button type="button" onclick="closeEventDetailModal()" class="text-slate-400 hover:text-white text-lg">&times;</button>
            </div>

            <div class="flex-1 overflow-y-auto custom-scrollbar space-y-3 pr-1 text-xs text-slate-300">
                <!-- Status & Node Info Grid -->
                <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 bg-slate-950/60 p-3 rounded-lg border border-slate-800">
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Node ID</span>
                        <span id="event-detail-node" class="font-mono text-cyan-300 font-semibold truncate block"></span>
                    </div>
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Kind</span>
                        <span id="event-detail-kind" class="font-mono text-slate-200"></span>
                    </div>
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Event Type</span>
                        <span id="event-detail-type" class="text-slate-200 font-semibold"></span>
                    </div>
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Status</span>
                        <span id="event-detail-status" class="font-bold uppercase text-slate-200"></span>
                    </div>
                </div>

                <!-- Row Telemetry Metrics -->
                <div class="grid grid-cols-3 gap-2.5 bg-slate-950/60 p-3 rounded-lg border border-slate-800 text-center">
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Rows Read</span>
                        <span id="event-detail-read" class="font-mono text-cyan-400 text-sm font-bold">0</span>
                    </div>
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Rows Written</span>
                        <span id="event-detail-written" class="font-mono text-emerald-400 text-sm font-bold">0</span>
                    </div>
                    <div>
                        <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Rows Affected</span>
                        <span id="event-detail-affected" class="font-mono text-purple-400 text-sm font-bold">0</span>
                    </div>
                </div>

                <!-- Execution Context -->
                <div class="space-y-1.5 bg-slate-950/40 p-3 rounded-lg border border-slate-800 font-mono text-[11px]">
                    <div class="flex justify-between py-0.5 border-b border-slate-800/60">
                        <span class="text-slate-500">Run ID:</span>
                        <span id="event-detail-run-id" class="text-slate-300 select-all"></span>
                    </div>
                    <div class="flex justify-between py-0.5 border-b border-slate-800/60">
                        <span class="text-slate-500">Execution ID:</span>
                        <span id="event-detail-exec-id" class="text-slate-300 select-all"></span>
                    </div>
                    <div class="flex justify-between py-0.5 border-b border-slate-800/60">
                        <span class="text-slate-500">Occurred At:</span>
                        <span id="event-detail-time" class="text-slate-300"></span>
                    </div>
                    <div class="flex justify-between py-0.5 border-b border-slate-800/60">
                        <span class="text-slate-500">OS User / Host:</span>
                        <span class="text-slate-300"><span id="event-detail-user"></span>@<span id="event-detail-host"></span></span>
                    </div>
                    <div class="flex justify-between py-0.5 border-b border-slate-800/60">
                        <span class="text-slate-500">Database User:</span>
                        <span id="event-detail-db-user" class="text-slate-300 font-mono"></span>
                    </div>
                    <div class="flex justify-between py-0.5 border-b border-slate-800/60">
                        <span class="text-slate-500">SPID / Session:</span>
                        <span id="event-detail-spid" class="text-cyan-400 font-mono font-bold"></span>
                    </div>
                    <div class="flex justify-between py-0.5">
                        <span class="text-slate-500">Options Path:</span>
                        <span id="event-detail-options" class="text-slate-300 truncate max-w-[280px]"></span>
                    </div>
                </div>

                <!-- Error Message if present -->
                <div id="event-detail-error-box" class="hidden bg-rose-950/40 border border-rose-900/60 rounded-lg p-3 space-y-1">
                    <span class="text-[10px] uppercase font-bold text-rose-400 block tracking-wider">Error Details</span>
                    <pre id="event-detail-error-text" class="text-rose-200 font-mono text-[11px] whitespace-pre-wrap select-all"></pre>
                </div>

                <!-- Node Output if present -->
                <div id="event-detail-output-box" class="hidden bg-cyan-950/30 border border-cyan-900/60 rounded-lg p-3 space-y-1">
                    <span class="text-[10px] uppercase font-bold text-cyan-400 block tracking-wider">Node Output (node_output)</span>
                    <pre id="event-detail-output-text" class="text-cyan-100 font-mono text-[11px] whitespace-pre-wrap select-all max-h-40 overflow-y-auto"></pre>
                </div>

                <!-- Raw JSON Accordion -->
                <div class="space-y-1">
                    <span class="text-[10px] text-slate-500 uppercase tracking-wider block">Raw Event JSON</span>
                    <pre id="event-detail-raw-json" class="p-2.5 bg-black/60 border border-slate-800 rounded font-mono text-[10px] text-slate-300 overflow-x-auto select-all max-h-40"></pre>
                </div>
            </div>

            <div class="flex items-center justify-end pt-3 border-t border-slate-800">
                <button type="button" onclick="closeEventDetailModal()" class="px-4 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition cursor-pointer">Close</button>
            </div>
        </div>
    </div>
    <div id="picker-modal" class="hidden fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-2xl w-full p-6 shadow-2xl flex flex-col space-y-4 max-h-[85vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-3">
                <div>
                    <h3 id="picker-modal-title" class="text-sm font-bold text-white">Select Component to Add</h3>
                    <p id="picker-modal-subtitle" class="text-xs text-slate-400">Choose a step type for this section.</p>
                </div>
                <button onclick="closeComponentPicker()" class="text-slate-400 hover:text-white">&times;</button>
            </div>
            <div class="p-1">
                <input type="text" id="picker-filter-input" aria-label="Filter components" oninput="filterPickerComponents(this.value)" placeholder="Filter components (e.g. assert, sql, http, template)..."
                       class="w-full bg-slate-950 border border-slate-700 rounded-md px-3 py-2 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500">
            </div>
            <div class="flex-1 overflow-y-auto custom-scrollbar space-y-2 pr-1" id="picker-components-list"></div>
            <div class="flex items-center justify-end pt-3 border-t border-slate-800">
                <button type="button" onclick="closeComponentPicker()" class="px-3.5 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition">Close</button>
            </div>
        </div>
    </div>
    <div id="file-browser-modal" class="hidden fixed inset-0 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4 z-50">
        <div class="bg-slate-900 border border-slate-800 rounded-xl max-w-2xl w-full p-5 shadow-2xl flex flex-col space-y-3 max-h-[85vh]">
            <div class="flex items-center justify-between border-b border-slate-800 pb-2.5">
                <div class="flex items-center space-x-2">
                    <span class="text-base">📁</span>
                    <div>
                        <h3 id="file-browser-title" class="text-sm font-bold text-white">Select File from Filesystem</h3>
                        <p id="file-browser-subtitle" class="text-xs text-slate-400">Choose a file from disk</p>
                    </div>
                </div>
                <button onclick="closeFileBrowser()" class="text-slate-400 hover:text-white text-lg leading-none cursor-pointer">&times;</button>
            </div>
            
            <div class="flex items-center space-x-2 bg-slate-950 border border-slate-800 rounded-lg px-3 py-1.5 text-xs text-slate-300">
                <span class="text-slate-500 font-mono">📁</span>
                <span id="file-browser-current-path" class="font-mono text-cyan-400 truncate flex-1">.</span>
                <button onclick="browseUp()" id="file-browser-up-btn" title="Go up to parent directory" class="px-2 py-0.5 text-[11px] font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 rounded border border-slate-700 transition cursor-pointer">
                    ⬆ Up
                </button>
                <button onclick="refreshFileBrowser()" title="Refresh directory" class="px-2 py-0.5 text-[11px] font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 rounded border border-slate-700 transition cursor-pointer">
                    🔄
                </button>
            </div>

            <div id="file-browser-error" class="hidden px-3 py-2 rounded-lg bg-red-950/80 border border-red-800/80 text-red-300 text-xs flex items-center justify-between">
                <div class="flex items-center space-x-2 truncate flex-1">
                    <span class="text-amber-400">⚠️</span>
                    <span id="file-browser-error-text" class="truncate font-mono"></span>
                </div>
                <button type="button" onclick="dismissFileBrowserError()" title="Dismiss message" class="text-red-400 hover:text-red-200 text-sm ml-2 cursor-pointer leading-none">&times;</button>
            </div>

            <div>
                <input type="text" id="file-browser-filter" aria-label="Filter files in this directory" oninput="filterBrowseResults(this.value)" placeholder="Filter files in this directory..."
                       class="w-full bg-slate-950 border border-slate-700 rounded-md px-3 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500">
            </div>

            <div class="flex-1 overflow-y-auto custom-scrollbar border border-slate-800/80 rounded-lg bg-slate-950/60 p-1 min-h-[260px] max-h-[360px]" id="file-browser-list">
            </div>

            <div class="flex items-center justify-between pt-2 border-t border-slate-800 text-xs">
                <div class="text-slate-400 text-[11px]" id="file-browser-count-text">0 items</div>
                <button type="button" onclick="closeFileBrowser()" class="px-3.5 py-1.5 font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md transition cursor-pointer">Cancel</button>
            </div>
        </div>
    </div>
    <script>
        const csrfToken = "{{.CSRFToken}}";
        let rawCatalog = {{.CatalogJSON}};
        const catalogData = Array.isArray(rawCatalog) ? rawCatalog : (typeof rawCatalog === 'string' ? JSON.parse(rawCatalog || '[]') : []);
        let currentScriptId = {{.ActiveScript.ID}};

        // Transparently attach CSRF and AJAX headers to all non-GET fetch requests
        const originalFetch = window.fetch;
        window.fetch = function(url, options) {
            options = options || {};
            const method = (options.method || 'GET').toUpperCase();
            if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
                if (!options.headers) {
                    options.headers = {};
                }
                if (options.headers instanceof Headers) {
                    options.headers.set('X-Requested-With', 'XMLHttpRequest');
                    if (!options.headers.has('X-CSRF-Token') && csrfToken) {
                        options.headers.set('X-CSRF-Token', csrfToken);
                    }
                } else if (Array.isArray(options.headers)) {
                    options.headers.push(['X-Requested-With', 'XMLHttpRequest']);
                    if (csrfToken) options.headers.push(['X-CSRF-Token', csrfToken]);
                } else {
                    options.headers['X-Requested-With'] = 'XMLHttpRequest';
                    if (csrfToken) options.headers['X-CSRF-Token'] = csrfToken;
                }
            }
            return originalFetch.call(this, url, options);
        };

        function switchTab(tab) {
            ['pipeline', 'config', 'options', 'runner', 'logs', 'settings'].forEach(t => {
                const el = document.getElementById('tab-' + t);
                const btn = document.getElementById('tab-btn-' + t);
                if (!el || !btn) return;
                if (t === tab) {
                    el.classList.remove('hidden');
                    btn.classList.add('bg-blue-600', 'text-white', 'shadow');
                    btn.classList.remove('text-slate-300');
                } else {
                    el.classList.add('hidden');
                    btn.classList.remove('bg-blue-600', 'text-white', 'shadow');
                    btn.classList.add('text-slate-300');
                }
            });
            if (tab === 'pipeline') {
                updateXMLPreviewResizer();
                updatePreview();
                setTimeout(updateActiveSectionFromScroll, 50);
            }
            if (tab === 'runner') populateQuickFilesList();
            if (tab === 'logs') initLogPage();
            if (tab === 'settings') loadSavedDatabases();
        }

        function filterComponents(q) {
            q = q.toLowerCase();
            document.querySelectorAll('.component-card').forEach(c => {
                const match = c.dataset.name.toLowerCase().includes(q) || c.dataset.type.toLowerCase().includes(q) || c.dataset.desc.toLowerCase().includes(q);
                c.style.display = match ? 'block' : 'none';
            });
        }

        function initSortables() {
            ['variables', 'databases', 'preflight', 'flow'].forEach(sec => {
                const container = document.getElementById('nodes-' + sec);
                if (container && !container.sortableInstance) {
                    container.sortableInstance = new Sortable(container, {
                        group: sec,
                        animation: 150,
                        ghostClass: 'sortable-ghost',
                        handle: '.drag-handle',
                        onEnd: function() {
                            const ids = Array.from(container.children)
                                .filter(c => c.dataset && c.dataset.nodeId)
                                .map(c => parseInt(c.dataset.nodeId));
                            fetch('/api/nodes/reorder', {
                                method: 'POST',
                                headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({script_id: currentScriptId, section: sec, node_ids: ids})
                            }).then(() => updatePreview());
                        }
                    });
                }
            });

            document.querySelectorAll('.container-drop-zone').forEach(zone => {
                if (!zone.sortableInstance) {
                    const sec = zone.dataset.section || 'flow';
                    const parentId = zone.dataset.parentId ? parseInt(zone.dataset.parentId) : null;
                    zone.sortableInstance = new Sortable(zone, {
                        group: 'nested-' + (parentId || 'zone'),
                        animation: 150,
                        ghostClass: 'sortable-ghost',
                        handle: '.drag-handle',
                        onEnd: function() {
                            const ids = Array.from(zone.children)
                                .filter(c => c.dataset && c.dataset.nodeId)
                                .map(c => parseInt(c.dataset.nodeId));
                            fetch('/api/nodes/reorder', {
                                method: 'POST',
                                headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({script_id: currentScriptId, section: sec, parent_node_id: parentId, node_ids: ids})
                            }).then(() => updatePreview());
                        }
                    });
                }
            });
        }

        function updatePreview() {
            fetch('/api/preview?script_id=' + currentScriptId)
                .then(r => r.text())
                .then(xml => {
                    const el = document.getElementById('live-xml-preview');
                    if (el) el.textContent = xml;
                });
        }

        let activePickerSection = 'flow';
        let activePickerParentId = null;

        function openComponentPicker(targetSection, parentId, contextLabel) {
            activePickerSection = targetSection || 'flow';
            activePickerParentId = parentId || null;
            const modal = document.getElementById('picker-modal');
            const title = document.getElementById('picker-modal-title');
            const subtitle = document.getElementById('picker-modal-subtitle');
            const filterInput = document.getElementById('picker-filter-input');
            filterInput.value = '';

            const sectionLabels = {
                'preflight': 'Preflight Step (<preflight>)',
                'flow': 'Flow Step (<flow>)',
                'variables': 'Pipeline Variable (<variables>)',
                'databases': 'Database Connection (<databases>)'
            };

            if (activePickerParentId && contextLabel) {
                title.textContent = 'Add Step to <' + contextLabel + '>';
                subtitle.textContent = 'Select a task, query, script, or nested container to insert into this <' + contextLabel + '> block.';
            } else {
                title.textContent = 'Add Component to ' + (sectionLabels[activePickerSection] || activePickerSection);
                subtitle.textContent = activePickerSection === 'preflight'
                    ? 'Select any validation gate, assertion, SQL check, HTTP probe, or script for preflight.'
                    : 'Select any task, conditional, loop, or step for the pipeline flowcore.';
            }

            renderPickerList('');
            modal.classList.remove('hidden');
            setTimeout(() => filterInput.focus(), 50);
        }

        function closeComponentPicker() {
            const modal = document.getElementById('picker-modal');
            if (modal) modal.classList.add('hidden');
        }

        function filterPickerComponents(query) {
            renderPickerList(query.toLowerCase());
        }

        function renderPickerList(query) {
            const container = document.getElementById('picker-components-list');
            container.innerHTML = '';

            // Filter components that are suitable for activePickerSection
            const items = catalogData.filter(c => {
                if (c.type === 'preflight') return false; // Container itself is already in the canvas
                if (activePickerSection === 'variables') return c.type === 'variable';
                if (activePickerSection === 'databases') return c.type === 'database';
                if (activePickerSection === 'preflight' || activePickerSection === 'flow') {
                    // Preflight and flow can execute tasks, assertions, queries, templates, conditionals, scripts, etc.
                    if (c.type === 'variable' || c.type === 'database') return false;
                }
                if (!query) return true;
                return c.name.toLowerCase().includes(query) ||
                       c.tag.toLowerCase().includes(query) ||
                       c.type.toLowerCase().includes(query) ||
                       c.description.toLowerCase().includes(query) ||
                       (c.category && c.category.toLowerCase().includes(query));
            });

            if (items.length === 0) {
                container.innerHTML = '<div class="p-6 text-center text-xs text-slate-500">No components match your filter.</div>';
                return;
            }

            items.forEach(c => {
                const div = document.createElement('button');
                div.type = 'button';
                div.className = 'w-full text-left focus-visible:ring-2 focus-visible:ring-blue-500 group bg-slate-950 hover:bg-slate-800 border border-slate-800 hover:border-slate-700 p-3 rounded-lg transition-all cursor-pointer flex items-center justify-between';
                div.onclick = () => {
                    closeComponentPicker();
                    openAddNodeModal(c.type, c.name, activePickerSection, activePickerParentId);
                };
                div.innerHTML = '<span>' +
                    '<span class="flex items-center space-x-2">' +
                        '<span class="text-xs font-bold text-slate-200 group-hover:text-cyan-400 transition-colors">&lt;' + c.tag + '&gt; ' + c.name + '</span>' +
                        '<span class="text-[10px] uppercase font-mono px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">' + (c.category || 'Step') + '</span>' +
                    '</span>' +
                    '<span class="block text-[11px] text-slate-400 mt-0.5 leading-relaxed">' + c.description + '</span>' +
                '</span>' +
                '<span class="text-xs text-slate-500 group-hover:text-white transition">Select &rarr;</span>';
                container.appendChild(div);
            });
        }

        function updateNodeModalGuideButton(nodeType) {
            const btn = document.getElementById('node-modal-guide-btn');
            if (!btn) return;
            if (nodeType === 'http_client') {
                btn.innerHTML = '<span>📖 HTTP Guide</span>';
                btn.title = 'Open HTTP / REST Client reference documentation and examples';
                btn.onclick = () => openHttpDocsModal();
                btn.classList.remove('hidden');
            } else if (nodeType === 'kafka') {
                btn.innerHTML = '<span>📖 Kafka Guide</span>';
                btn.title = 'Open Kafka read/write, SQL integration, TLS, SASL, and examples guide';
                btn.onclick = () => openDocModal('kafka');
                btn.classList.remove('hidden');
            } else if (nodeType === 'database' || nodeType === 'sql' || nodeType === 'sql_bulk') {
                btn.innerHTML = '<span>📖 DB Guide</span>';
                btn.title = 'Open database connection strings and driver guide';
                btn.onclick = () => openDbDocsModal(getModalCurrentDriver());
                btn.classList.remove('hidden');
            } else if (nodeType === 'assert') {
                btn.innerHTML = '<span>📖 Assert Guide</span>';
                btn.title = 'Open assertion syntax and data quality rules guide';
                btn.onclick = () => openDocModal('assert');
                btn.classList.remove('hidden');
            } else if (nodeType === 'file_read') {
                btn.innerHTML = '<span>📖 File Read Guide</span>';
                btn.title = 'Open file read documentation and examples';
                btn.onclick = () => openDocModal('file_read');
                btn.classList.remove('hidden');
            } else if (nodeType === 'file_save') {
                btn.innerHTML = '<span>📖 File Save Guide</span>';
                btn.title = 'Open file save documentation and examples';
                btn.onclick = () => openDocModal('file_save');
                btn.classList.remove('hidden');
            } else if (nodeType === 'excel_read') {
                btn.innerHTML = '<span>📖 Excel Read Guide</span>';
                btn.title = 'Open Excel read (.xlsx) documentation and examples';
                btn.onclick = () => openDocModal('excel_read');
                btn.classList.remove('hidden');
            } else if (nodeType === 'excel_write') {
                btn.innerHTML = '<span>📖 Excel Write Guide</span>';
                btn.title = 'Open Excel write (.xlsx) documentation and examples';
                btn.onclick = () => openDocModal('excel_write');
                btn.classList.remove('hidden');
            } else if (nodeType === 'json_path') {
                btn.innerHTML = '<span>📖 JSONPath Guide</span>';
                btn.title = 'Open JSONPath syntax and query guide';
                btn.onclick = () => openDocModal('json_path');
                btn.classList.remove('hidden');
            } else if (nodeType === 'yaml_path') {
                btn.innerHTML = '<span>📖 YAMLPath Guide</span>';
                btn.title = 'Open YAMLPath syntax and query guide';
                btn.onclick = () => openDocModal('yaml_path');
                btn.classList.remove('hidden');
            } else if (nodeType === 'xml_xpath' || nodeType === 'xml_path') {
                btn.innerHTML = '<span>📖 XPath Guide</span>';
                btn.title = 'Open XML XPath query guide and examples';
                btn.onclick = () => openDocModal('xml_xpath');
                btn.classList.remove('hidden');
            } else if (nodeType === 'script') {
                btn.innerHTML = '<span>📜 Script Guide</span>';
                btn.title = 'Open script runtimes, Go interpreter, and cross-platform guide';
                btn.onclick = () => openDocModal('script');
                btn.classList.remove('hidden');
            } else if (nodeType === 'kv' || nodeType === 'kv_bulk') {
                btn.innerHTML = '<span>🗄️ KV Guide</span>';
                btn.title = 'Open Key-Value store operations and connection guide';
                btn.onclick = () => openDocModal('kv');
                btn.classList.remove('hidden');
            } else if (nodeType === 'sql') {
                btn.innerHTML = '<span>⚡ SQL Guide</span>';
                btn.title = 'Open SQL statements, transactions, and intelligent query detection guide';
                btn.onclick = () => openDocModal('sql');
                btn.classList.remove('hidden');
            } else if (nodeType === 'sql_bulk') {
                btn.innerHTML = '<span>🚀 SQL Bulk Guide</span>';
                btn.title = 'Open high-performance bulk replication guide and tuning matrix';
                btn.onclick = () => openDocModal('sql_bulk');
                btn.classList.remove('hidden');
            } else if (nodeType === 'template') {
                btn.innerHTML = '<span>📄 Template Guide</span>';
                btn.title = 'Open Go text/template guide and syntax examples';
                btn.onclick = () => openDocModal('template');
                btn.classList.remove('hidden');
            } else if (nodeType === 'template_html' || nodeType === 'html_template') {
                btn.innerHTML = '<span>🌐 HTML Template Guide</span>';
                btn.title = 'Open context-aware HTML template guide and XSS protection reference';
                btn.onclick = () => openDocModal('template_html');
                btn.classList.remove('hidden');
            } else if (nodeType === 'variable' || nodeType === 'variables') {
                btn.innerHTML = '<span>📦 Variable Guide</span>';
                btn.title = 'Open variable declaration, type conversion, and interpolation guide';
                btn.onclick = () => openDocModal('variable');
                btn.classList.remove('hidden');
            } else if (nodeType === 'group') {
                btn.innerHTML = '<span>📦 Group Guide</span>';
                btn.title = 'Open execution group, transaction boundaries, and savepoint reference';
                btn.onclick = () => openDocModal('group');
                btn.classList.remove('hidden');
            } else if (nodeType === 'preflight') {
                btn.innerHTML = '<span>🛫 Preflight Guide</span>';
                btn.title = 'Open preflight validation gates, readiness checks, and split execution guide';
                btn.onclick = () => openDocModal('preflight');
                btn.classList.remove('hidden');
            } else if (nodeType === 'foreach' || nodeType === 'loop') {
                btn.innerHTML = '<span>🔁 Foreach Loop Guide</span>';
                btn.title = 'Open foreach loop cursor streaming, variable mapping, and batch guide';
                btn.onclick = () => openDocModal('foreach');
                btn.classList.remove('hidden');
            } else if (nodeType === 'while') {
                btn.innerHTML = '<span>🔄 While Loop Guide</span>';
                btn.title = 'Open while loop polling, iteration limits, and WHILE_INDEX guide';
                btn.onclick = () => openDocModal('while');
                btn.classList.remove('hidden');
            } else if (nodeType === 'parallel') {
                btn.innerHTML = '<span>⚡ Parallel Execution Guide</span>';
                btn.title = 'Open concurrent execution, worker thread pool, and synchronization guide';
                btn.onclick = () => openDocModal('parallel');
                btn.classList.remove('hidden');
            } else if (nodeType === 'if') {
                btn.innerHTML = '<span>🔀 If / Then / Else Guide</span>';
                btn.title = 'Open conditional branching, expression evaluation, and then/else guide';
                btn.onclick = () => openDocModal('if');
                btn.classList.remove('hidden');
            } else if (nodeType === 'lock') {
                btn.innerHTML = '<span>🔒 Distributed Lock Guide</span>';
                btn.title = 'Open distributed mutual-exclusion lock container guide';
                btn.onclick = () => openDocModal('lock');
                btn.classList.remove('hidden');
            } else if (nodeType === 'hdfs') {
                btn.innerHTML = '<span>🐘 HDFS / Hadoop Guide</span>';
                btn.title = 'Open HDFS, WebHDFS, Hive, Trino, and Hadoop ecosystem guide';
                btn.onclick = () => openDocModal('hdfs');
                btn.classList.remove('hidden');
            } else if (nodeType === 'hadoop_job' || nodeType === 'livy') {
                btn.innerHTML = '<span>🚀 Hadoop / Livy Job Guide</span>';
                btn.title = 'Open Apache Livy Spark batch and Hadoop job submission guide';
                btn.onclick = () => openDocModal('hadoop_job');
                btn.classList.remove('hidden');
            } else if (nodeType === 'yarn_job') {
                btn.innerHTML = '<span>🧶 YARN Job Guide</span>';
                btn.title = 'Open YARN ResourceManager REST API job submission guide';
                btn.onclick = () => openDocModal('yarn_job');
                btn.classList.remove('hidden');
            } else {
                btn.classList.add('hidden');
            }
        }

        function openAddNodeModal(nodeType, name, defaultSection, parentNodeId) {
            const meta = catalogData.find(c => c.type === nodeType);
            if (!meta) return;
            const targetSec = defaultSection || meta.section || 'flow';
            document.getElementById('modal-node-id').value = '';
            document.getElementById('modal-parent-node-id').value = parentNodeId ? String(parentNodeId) : '';
            document.getElementById('modal-node-type').value = nodeType;
            const secSelect = document.getElementById('modal-node-section');
            if (secSelect) secSelect.value = targetSec;
            document.getElementById('modal-title').textContent = (parentNodeId ? 'Add Nested <' : 'Add <') + meta.tag + '> ' + meta.name;
            document.getElementById('modal-subtitle').textContent = meta.description;
            document.getElementById('modal-content-text').value = '';
            updateNodeModalGuideButton(nodeType);
            renderModalFields(meta, {});
            document.getElementById('node-modal').classList.remove('hidden');
        }

        function openEditNode(nodeId) {
            fetch('/api/nodes/get?id=' + nodeId)
                .then(r => {
                    if (!r.ok) throw new Error('HTTP ' + r.status);
                    return r.json();
                })
                .then(node => {
                    const meta = catalogData.find(c => c.type === node.node_type) || {
                        type: node.node_type,
                        tag: node.node_type,
                        name: node.node_type,
                        description: 'Custom component',
                        fields: [],
                        has_content: !!node.content_text
                    };
                    document.getElementById('modal-node-id').value = node.id;
                    document.getElementById('modal-parent-node-id').value = node.parent_node_id ? String(node.parent_node_id) : '';
                    document.getElementById('modal-node-type').value = node.node_type;
                    document.getElementById('modal-node-section').value = node.section;
                    document.getElementById('modal-title').textContent = 'Edit <' + meta.tag + '> ' + (meta.name || node.node_type);
                    document.getElementById('modal-subtitle').textContent = meta.description || '';
                    updateNodeModalGuideButton(node.node_type);
                    renderModalFields(meta, node.attributes || {});
                    const contentBox = document.getElementById('modal-content-container');
                    if (meta.has_content || (node.content_text && node.content_text.trim() !== '')) {
                        contentBox.classList.remove('hidden');
                        document.getElementById('modal-content-text').value = node.content_text || '';
                    } else {
                        contentBox.classList.add('hidden');
                    }
                    document.getElementById('node-modal').classList.remove('hidden');
                })
                .catch(err => {
                    console.error('Error fetching node:', err);
                    alert('Failed to load node: ' + err);
                });
        }

        function openEditNodeModal(nodeId, nodeType, section, attrs, content) {
            openEditNode(nodeId);
        }

        const FLOW_COMMON_ATTRIBUTES = [
            'id', 'description', 'timeout', 'condition', 'cond', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'
        ];

        const FLOW_NODE_ATTRIBUTES = {
            'script': ['id', 'language', 'lang', 'file_path', 'file', 'path', 'input_variable', 'output_variable', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'sql': ['id', 'db', 'database', 'input_variable', 'output_variable', 'timeout', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'sql_bulk': ['id', 'db', 'database', 'target_table', 'target_db', 'target_database', 'batch_size', 'input_variable', 'output_variable', 'stage_store', 'stage_prefix', 'stage_format', 'tablock', 'check_constraints', 'fire_triggers', 'keep_nulls', 'timeout', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'group': ['id', 'name', 'transaction', 'session', 'pin_connection', 'pin_conn', 'sticky', 'tx', 'db', 'database', 'timeout', 'condition', 'cond', 'input_variable', 'equals', 'val', 'value', 'if_val', 'if_equals', 'description'],
            'foreach': ['id', 'db', 'database', 'input_variable', 'stream', 'buffer', 'mode', 'language', 'lang', 'description'],
            'loop': ['id', 'db', 'database', 'input_variable', 'stream', 'buffer', 'mode', 'language', 'lang', 'description'],
            'while': ['id', 'condition', 'cond', 'input_variable', 'equals', 'val', 'value', 'if_val', 'if_equals', 'max_iterations', 'max_loops', 'description'],
            'parallel': ['max_threads', 'threads', 'concurrency', 'description'],
            'lock': ['id', 'name', 'db', 'database', 'key', 'timeout', 'ttl', 'description'],
            'if': ['id', 'condition', 'cond', 'input_variable', 'equals', 'val', 'value', 'if_val', 'if_equals', 'description'],
            'http_client': ['id', 'uri', 'url', 'method', 'headers', 'content_type', 'data', 'output_variable', 'status_code_var', 'status_code_variable', 'status_var', 'status_variable', 'timeout', 'follow_redirects', 'max_redirects', 'cookie_jar', 'tls_insecure_skip_verify', 'proxy', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'kv': ['id', 'db', 'database', 'op', 'operation', 'bucket', 'key', 'value', 'val', 'input_variable', 'output_variable', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'kv_bulk': ['id', 'db', 'database', 'target_db', 'target_database', 'bucket', 'target_bucket', 'target_table', 'batch_size', 'input_variable', 'output_variable', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'excel_read': ['id', 'file', 'sheet', 'header', 'output_variable', 'description'],
            'excel_write': ['id', 'file', 'sheet', 'db', 'database', 'input_variable', 'description'],
            'template': ['id', 'file', 'engine', 'output_variable', 'mode', 'name', 'description'],
            'template_html': ['id', 'file', 'engine', 'output_variable', 'mode', 'name', 'description'],
            'html_template': ['id', 'file', 'engine', 'output_variable', 'mode', 'name', 'description'],
            'file_read': ['id', 'path', 'file', 'filename', 'output_variable', 'description'],
            'file_save': ['id', 'path', 'file', 'filename', 'input_variable', 'append', 'description'],
            'json_path': ['id', 'input_variable', 'path', 'jsonpath', 'output_variable', 'mode', 'file', 'description'],
            'yaml_path': ['id', 'input_variable', 'path', 'yamlpath', 'output_variable', 'mode', 'file', 'description'],
            'xml_xpath': ['id', 'input_variable', 'xpath', 'output_variable', 'mode', 'file', 'description'],
            'xml_path': ['id', 'input_variable', 'xpath', 'output_variable', 'mode', 'file', 'description'],
            'assert': ['id', 'input_variable', 'equals', 'value', 'operator', 'message', 'on_failure', 'output_variable', 'fail_val', 'description'],
            'hdfs': ['id', 'db', 'database', 'store', 'op', 'operation', 'remote_path', 'path', 'dest_path', 'destination', 'to', 'local_path', 'local_file', 'file', 'overwrite', 'recursive', 'output_variable', 'timeout', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'hadoop_job': ['id', 'engine', 'mode', 'url', 'uri', 'endpoint', 'auth', 'user', 'username', 'password', 'pass', 'spn', 'keytab', 'ccache', 'principal', 'realm', 'krb5_conf', 'tls_insecure_skip_verify', 'file', 'class_name', 'args', 'conf', 'queue', 'name', 'job_name', 'wait', 'poll_interval', 'timeout', 'output_variable', 'job_id_var', 'app_id_var', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'livy': ['id', 'url', 'uri', 'endpoint', 'auth', 'user', 'username', 'password', 'pass', 'spn', 'keytab', 'ccache', 'principal', 'realm', 'krb5_conf', 'tls_insecure_skip_verify', 'file', 'class_name', 'args', 'conf', 'queue', 'name', 'job_name', 'wait', 'poll_interval', 'timeout', 'output_variable', 'job_id_var', 'app_id_var', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'yarn_job': ['id', 'url', 'uri', 'endpoint', 'auth', 'user', 'username', 'password', 'pass', 'spn', 'keytab', 'ccache', 'principal', 'realm', 'krb5_conf', 'tls_insecure_skip_verify', 'queue', 'name', 'job_name', 'wait', 'poll_interval', 'timeout', 'output_variable', 'job_id_var', 'app_id_var', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'kafka': ['id', 'operation', 'brokers', 'topic', 'group', 'start_offset', 'commit_offsets', 'input_variable', 'output_variable', 'db', 'target_table', 'timeout', 'idle_timeout', 'max_messages', 'max_message_bytes', 'max_batch_bytes', 'tls', 'tls_ca_file', 'tls_cert_file', 'tls_key_file', 'tls_server_name', 'sasl_mechanism', 'sasl_username', 'sasl_password', 'description', 'retries', 'retry_delay', 'retry_backoff', 'retry_max_delay', 'retry_on'],
            'database': ['name', 'driver', 'connection_string', 'workload', 'max_open_conns', 'max_idle_conns', 'conn_max_lifetime_seconds', 'conn_max_idle_time_seconds', 'description'],
            'variable': ['id', 'name', 'value', 'type', 'description'],
            'preflight': ['id', 'description']
        };

        const FLOW_ATTR_VALUE_PRESETS = {
            'language': ['powershell', 'pwsh', 'shell', 'bash', 'cmd', 'go', 'lua', 'git-bash', 'zsh', 'dotnet-script', 'csx'],
            'lang': ['powershell', 'pwsh', 'shell', 'bash', 'cmd', 'go', 'lua', 'git-bash', 'zsh', 'dotnet-script', 'csx'],
            'op': ['get', 'put', 'delete', 'scan', 'list', 'stat', 'mkdir', 'move'],
            'on_failure': ['halt', 'warn', 'continue', 'set_var'],
            'retry_backoff': ['exponential', 'linear', 'fixed'],
            'stream': ['true', 'false'],
            'buffer': ['true', 'false'],
            'append': ['false', 'true'],
            'tablock': ['true', 'false'],
            'check_constraints': ['true', 'false'],
            'fire_triggers': ['true', 'false'],
            'keep_nulls': ['true', 'false'],
            'transaction': ['true', 'false'],
            'session': ['true', 'false'],
            'tx': ['true', 'false'],
            'header': ['true', 'false'],
            'workload': ['oltp', 'bulk', 'analytics', 'batch', 'hadoop', 'warehouse'],
            'mode': ['stream', 'buffer', 'value', 'json', 'json_array', 'text', 'xml', 'yaml', 'summary'],
            'method': ['GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD'],
            'operation': ['read', 'write'],
            'start_offset': ['earliest', 'latest'],
            'commit_offsets': ['true', 'false'],
            'timeout': ['10s', '30s', '1m', '5m', '10m', '1h'],
            'idle_timeout': ['500ms', '1s', '2s', '5s', '10s'],
            'retry_interval': ['1s', '2s', '5s', '10s', '30s'],
            'engine': ['text', 'html'],
            'type': ['string', 'int', 'bool', 'float', 'datetime', 'date']
        };

        function getCurrentNodeMeta() {
            const nodeType = document.getElementById('modal-node-type')?.value;
            return catalogData.find(c => c.type === nodeType) || { type: nodeType, fields: [] };
        }

        function getAllowedCustomAttributeNames(meta) {
            const nodeType = (meta?.type || meta?.tag || document.getElementById('modal-node-type')?.value || '').toLowerCase();
            const set = new Set();
            if (meta && Array.isArray(meta.fields)) {
                meta.fields.forEach(f => { if (f.name) set.add(f.name); });
            }
            if (FLOW_NODE_ATTRIBUTES[nodeType]) {
                FLOW_NODE_ATTRIBUTES[nodeType].forEach(a => set.add(a));
            }
            FLOW_COMMON_ATTRIBUTES.forEach(a => set.add(a));
            return Array.from(set).sort();
        }

        function getAvailableAttributesForNode(meta) {
            const allAllowed = getAllowedCustomAttributeNames(meta);
            const inUse = new Set();
            if (meta && Array.isArray(meta.fields)) {
                meta.fields.forEach(f => { if (f.name) inUse.add(f.name); });
            }
            const customContainer = document.getElementById('modal-custom-attrs');
            if (customContainer) {
                customContainer.querySelectorAll('.custom-attr-key-select').forEach(el => {
                    if (el.value && el.value !== '__custom__') inUse.add(el.value);
                });
                customContainer.querySelectorAll('.custom-attr-key-input').forEach(el => {
                    if (el.value && el.value.trim()) inUse.add(el.value.trim());
                });
            }
            return allAllowed.filter(attr => !inUse.has(attr));
        }

        function addCustomAttributeRow(name, value, availableNames) {
            const container = document.getElementById('modal-custom-attrs');
            if (!container) return;

            const row = document.createElement('div');
            row.className = 'flex items-center space-x-2 custom-attr-row';
            const safeVal = (value || '').replace(/"/g, '&quot;');
            const currentName = (name || '').trim();

            const meta = window.currentNodeMeta || getCurrentNodeMeta();
            const allowed = getAllowedCustomAttributeNames(meta);

            const optionList = Array.isArray(availableNames) ? [...availableNames] : [];
            if (currentName && !optionList.includes(currentName) && allowed.includes(currentName)) {
                optionList.unshift(currentName);
            }
            optionList.sort();

            const isCustom = currentName !== '' && !allowed.includes(currentName);
            const selectVal = isCustom ? '__custom__' : currentName;

            let optsHtml = '<option value="">-- Select Attribute --</option>';
            optionList.forEach(attr => {
                const sel = attr === selectVal ? ' selected' : '';
                optsHtml += '<option value="' + attr + '"' + sel + '>' + attr + '</option>';
            });
            optsHtml += '<option value="__custom__"' + (isCustom ? ' selected' : '') + '>Custom Attribute...</option>';

            const selectClass = 'custom-attr-key-select ' + (isCustom ? 'w-1/4' : 'w-1/3') + ' bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500';
            const inputClass = 'custom-attr-key-input ' + (isCustom ? 'w-1/4' : 'hidden') + ' bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500';

            const datalistId = 'dl-attr-' + Math.random().toString(36).substr(2, 9);
            const presets = FLOW_ATTR_VALUE_PRESETS[currentName] || [];
            let datalistHtml = '<datalist id="' + datalistId + '">';
            presets.forEach(p => {
                datalistHtml += '<option value="' + p + '">';
            });
            datalistHtml += '</datalist>';

            row.innerHTML = 
                '<select aria-label="Attribute name" class="' + selectClass + '" onchange="onCustomAttrKeyChanged(this, \'' + datalistId + '\')">' +
                    optsHtml +
                '</select>' +
                '<input type="text" aria-label="Custom attribute name" placeholder="attribute_name" value="' + (isCustom ? currentName.replace(/"/g, '&quot;') : '') + '" class="' + inputClass + '">' +
                '<input type="text" aria-label="Attribute value" list="' + datalistId + '" placeholder="value" value="' + safeVal + '" class="custom-attr-val flex-1 bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">' +
                datalistHtml +
                '<button type="button" onclick="this.closest(\'.custom-attr-row\').remove()" class="p-1.5 hover:bg-red-950/60 text-slate-400 hover:text-red-400 rounded text-xs" title="Remove attribute">&times;</button>';

            container.appendChild(row);
        }

        function onCustomAttrKeyChanged(selectEl, datalistId) {
            const row = selectEl.closest('.custom-attr-row');
            if (!row) return;
            const customInput = row.querySelector('.custom-attr-key-input');
            const valInput = row.querySelector('.custom-attr-val');
            const datalist = row.querySelector('#' + datalistId);

            if (selectEl.value === '__custom__') {
                selectEl.className = 'custom-attr-key-select w-1/4 bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500';
                customInput.classList.remove('hidden');
                customInput.focus();
            } else {
                selectEl.className = 'custom-attr-key-select w-1/3 bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500';
                customInput.classList.add('hidden');
                customInput.value = '';
            }

            const attrKey = selectEl.value;
            const presets = FLOW_ATTR_VALUE_PRESETS[attrKey] || [];
            if (datalist) {
                datalist.innerHTML = presets.map(p => '<option value="' + p + '">').join('');
            }
            if (presets.length > 0 && !valInput.value) {
                valInput.placeholder = 'e.g. ' + presets[0];
            } else {
                valInput.placeholder = 'value';
            }
        }

        function getDefinedDatabases() {
            const dbNames = new Set();
            const dbSection = document.getElementById('nodes-databases');
            if (dbSection) {
                dbSection.querySelectorAll('.node-card').forEach(card => {
                    const name = card.dataset.name;
                    if (name && name.trim()) dbNames.add(name.trim());
                });
            }
            return Array.from(dbNames);
        }

        function renderModalFields(meta, currentValues) {
            window.currentNodeMeta = meta || getCurrentNodeMeta();
            const container = document.getElementById('modal-fields-container');
            container.innerHTML = '';
            const recognized = new Set();
            const definedDbs = getDefinedDatabases();

            (meta.fields || []).forEach(f => {
                recognized.add(f.name);
                const val = currentValues[f.name] !== undefined ? currentValues[f.name] : (f.default || '');
                const div = document.createElement('div');
                div.className = 'space-y-1';
                let inputHtml = '';
                if (f.name === 'db') {
                    // For database references, render a datalist with pulldown selection + free typing
                    let optionsHtml = '<option value="">-- Select Defined Database --</option>';
                    definedDbs.forEach(d => {
                        optionsHtml += '<option value="' + d + '" ' + (d === val ? 'selected' : '') + '>' + d + '</option>';
                    });
                    if (val && !definedDbs.includes(val)) {
                        optionsHtml += '<option value="' + val + '" selected>' + val + ' (custom)</option>';
                    }
                    inputHtml = '<div class="space-y-1">' +
                        '<select aria-label="Select defined database" id="db-select-' + f.name + '" onchange="document.getElementById(\'db-input-' + f.name + '\').value = this.value" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">' +
                            optionsHtml +
                        '</select>' +
                        '<input type="text" id="db-input-' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="Or enter database connection name..." oninput="document.getElementById(\'db-select-' + f.name + '\').value = this.value" class="w-full bg-slate-950 border border-slate-700/60 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                    '</div>';
                } else if (f.type === 'select') {
                    const opts = (f.options || []).map(o => '<option value="' + o + '" ' + (o === val ? 'selected' : '') + '>' + o + '</option>').join('');
                    inputHtml = '<select id="attr_' + f.name + '" name="attr_' + f.name + '" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">' + opts + '</select>';
                } else if (f.name === 'connection_string') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. sqlserver://... or postgresql://... or ./data.db" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Supports &#123;&#123;Variables&#125;&#125; &amp; encrypted secrets</span>' +
                            '<a href="javascript:void(0)" onclick="openDbDocsModal(getModalCurrentDriver())" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open driver documentation and example connection strings">Driver Reference &amp; Syntax ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'url' && (meta.type === 'http_client' || meta.tag === 'http_client')) {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. https://api.example.com/v1/data or &#123;&#123;BaseUrl&#125;&#125;/endpoint" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Supports &#123;&#123;Variables&#125;&#125; &amp; query parameters</span>' +
                            '<a href="javascript:void(0)" onclick="openHttpDocsModal(\'attributes\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open HTTP Client documentation">HTTP Reference &amp; Examples ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'headers' && (meta.type === 'http_client' || meta.tag === 'http_client')) {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. {&quot;Authorization&quot;:&quot;Bearer &#123;&#123;Token&#125;&#125;&quot;} or Content-Type:application/json" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Supports JSON or K1:V1,K2:V2 formats</span>' +
                            '<a href="javascript:void(0)" onclick="openHttpDocsModal(\'headers\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open Headers &amp; Auth reference">Header Syntax &amp; Auth ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'condition' && meta.type === 'assert') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. gt .RecordCount 0 or eq .Status &quot;ready&quot;" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Boolean test or Go template condition</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'assert\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open assertion condition reference">Assertion Rules &amp; Syntax ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'query' && meta.type === 'json_path') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. $.items[*].id or $..book[0]" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>JSONPath expression query</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'json_path\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open JSONPath syntax reference">JSONPath Syntax ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'query' && meta.type === 'yaml_path') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. spec.replicas or $.database.host" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>YAML path expression</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'yaml_path\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open YAMLPath syntax reference">YAMLPath Syntax ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'query' && (meta.type === 'xml_xpath' || meta.type === 'xml_path')) {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="e.g. //book/title/text() or //item[@id=\'101\']" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>XPath query expression</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'xml_xpath\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open XPath syntax reference">XPath Syntax ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'path' && meta.type === 'file_read') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="./data/input.json or &#123;&#123;FilePath&#125;&#125;" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Supports &#123;&#123;Variables&#125;&#125;</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'file_read\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open File Read reference">File Read Guide ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'path' && meta.type === 'file_save') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="./output/result.csv or &#123;&#123;OutFile&#125;&#125;" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Supports &#123;&#123;Variables&#125;&#125;</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'file_save\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open File Save reference">File Save Guide ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'file' && meta.type === 'excel_read') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="./spreadsheets/Accounts.xlsx or &#123;&#123;ExcelFile&#125;&#125;" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Path to .xlsx file</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'excel_read\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open Excel Read reference">Excel Read Guide ↗</a>' +
                        '</div>' +
                    '</div>';
                } else if (f.name === 'file' && meta.type === 'excel_write') {
                    inputHtml = '<div class="space-y-1">' +
                        '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" placeholder="./reports/Sales.xlsx or &#123;&#123;OutFile&#125;&#125;" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-cyan-300 font-mono focus:outline-none focus:border-blue-500">' +
                        '<div class="flex justify-between items-center text-[10px] text-slate-500">' +
                            '<span>Path to destination .xlsx file</span>' +
                            '<a href="javascript:void(0)" onclick="openDocModal(\'excel_write\')" class="text-cyan-400 hover:text-cyan-300 hover:underline cursor-pointer" title="Open Excel Write reference">Excel Write Guide ↗</a>' +
                        '</div>' +
                    '</div>';
                } else {
                    inputHtml = '<input type="text" id="attr_' + f.name + '" name="attr_' + f.name + '" value="' + (val || '').replace(/"/g, '&quot;') + '" class="w-full bg-slate-950 border border-slate-700 rounded p-1.5 text-xs text-white focus:outline-none focus:border-blue-500">';
                }
                let labelExtra = '';
                if (f.name === 'connection_string') {
                    labelExtra = '<button type="button" onclick="openDbDocsModal(getModalCurrentDriver())" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View documentation, connection string parameters, and real-world examples from database_connection_strings.md"><span>📖 Connection String Guide</span></button>';
                } else if ((f.name === 'uri' || f.name === 'url') && (meta.type === 'http_client' || meta.tag === 'http_client')) {
                    labelExtra = '<button type="button" onclick="openHttpDocsModal()" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View HTTP Client documentation, headers, and request examples from docs/http_client.md"><span>📖 HTTP Client Guide</span></button>';
                } else if ((f.name === 'operation' || f.name === 'brokers' || f.name === 'topic' || f.name === 'commit_offsets' || f.name === 'idle_timeout' || f.name === 'db' || f.name === 'input_variable' || f.name === 'output_variable') && meta.type === 'kafka') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'kafka\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View Kafka read/write, commit_offsets, idle_timeout, SQL integration, TLS, and SASL guidance"><span>📖 Kafka Guide</span></button>';
                } else if (f.name === 'headers' && (meta.type === 'http_client' || meta.tag === 'http_client')) {
                    labelExtra = '<button type="button" onclick="openHttpDocsModal(\'headers\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View HTTP request headers and authentication reference"><span>Header Reference ↗</span></button>';
                } else if ((f.name === 'operator' || f.name === 'input_variable') && meta.type === 'assert') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'assert\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View assertion syntax and condition rules from docs/assert.md"><span>📖 Assertion Guide</span></button>';
                } else if ((f.name === 'path' || f.name === 'file') && meta.type === 'file_read') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'file_read\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View file read documentation from docs/file_read.md"><span>📖 File Read Guide</span></button>';
                } else if ((f.name === 'path' || f.name === 'file') && meta.type === 'file_save') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'file_save\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View file save documentation from docs/file_save.md"><span>📖 File Save Guide</span></button>';
                } else if ((f.name === 'file' || f.name === 'sheet') && meta.type === 'excel_read') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'excel_read\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View Excel read documentation from docs/excel_read.md"><span>📖 Excel Read Guide</span></button>';
                } else if ((f.name === 'file' || f.name === 'sheet') && meta.type === 'excel_write') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'excel_write\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View Excel write documentation from docs/excel_write.md"><span>📖 Excel Write Guide</span></button>';
                } else if ((f.name === 'path' || f.name === 'input_variable') && meta.type === 'json_path') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'json_path\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View JSONPath documentation from docs/json_path.md"><span>📖 JSONPath Guide</span></button>';
                } else if ((f.name === 'path' || f.name === 'input_variable') && meta.type === 'yaml_path') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'yaml_path\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View YAMLPath documentation from docs/yaml_path.md"><span>📖 YAMLPath Guide</span></button>';
                } else if ((f.name === 'xpath' || f.name === 'input_variable') && (meta.type === 'xml_xpath' || meta.type === 'xml_path')) {
                    labelExtra = '<button type="button" onclick="openDocModal(\'xml_xpath\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View XML XPath documentation from docs/xml_path.md"><span>📖 XPath Guide</span></button>';
                } else if ((f.name === 'language' || f.name === 'output_variable' || f.name === 'input_variable') && meta.type === 'script') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'script\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View script engines, Go interpreter, and runtime examples from docs/script.md"><span>📜 Script Guide</span></button>';
                } else if ((f.name === 'op' || f.name === 'bucket' || f.name === 'key' || f.name === 'db' || f.name === 'value') && (meta.type === 'kv' || meta.type === 'kv_bulk')) {
                    labelExtra = '<button type="button" onclick="openDocModal(\'kv\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View Key-Value store operations, drivers, and examples from docs/kv.md"><span>🗄️ KV Guide</span></button>';
                } else if ((f.name === 'db' || f.name === 'output_variable' || f.name === 'input_variable') && meta.type === 'sql') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'sql\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View SQL query syntax, transactions, and intelligent detection from docs/sql.md"><span>⚡ SQL Guide</span></button>';
                } else if ((f.name === 'target_table' || f.name === 'batch_size' || f.name === 'tablock' || f.name === 'db') && meta.type === 'sql_bulk') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'sql_bulk\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View bulk streaming replication and high-performance tuning from docs/sql_bulk.md"><span>🚀 SQL Bulk Guide</span></button>';
                } else if ((f.name === 'output_variable' || f.name === 'file') && meta.type === 'template') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'template\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View Go text/template syntax, variables, and examples from docs/template.md"><span>📄 Template Guide</span></button>';
                } else if ((f.name === 'output_variable' || f.name === 'file') && (meta.type === 'template_html' || meta.type === 'html_template')) {
                    labelExtra = '<button type="button" onclick="openDocModal(\'template_html\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View context-aware HTML template guide and XSS protection from docs/template_html.md"><span>🌐 HTML Template Guide</span></button>';
                } else if ((f.name === 'name' || f.name === 'type' || f.name === 'value') && (meta.type === 'variable' || meta.type === 'variables')) {
                    labelExtra = '<button type="button" onclick="openDocModal(\'variable\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View variable declaration, type conversion, and interpolation guide from docs/variable.md"><span>📦 Variable Guide</span></button>';
                } else if ((f.name === 'transaction' || f.name === 'session' || f.name === 'tx' || f.name === 'db' || f.name === 'condition' || f.name === 'input_variable') && meta.type === 'group') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'group\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View execution group, transaction boundaries, and savepoint reference from docs/group.md"><span>📦 Group Guide</span></button>';
                } else if ((f.name === 'id' || f.name === 'description') && meta.type === 'preflight') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'preflight\')" class="text-[11px] text-amber-400 hover:text-amber-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View preflight setup, validation gates, and execution options from docs/preflight.md"><span>🛫 Preflight Guide</span></button>';
                } else if ((f.name === 'db' || f.name === 'stream' || f.name === 'buffer' || f.name === 'mode' || f.name === 'input_variable' || f.name === 'language') && (meta.type === 'foreach' || meta.type === 'loop')) {
                    labelExtra = '<button type="button" onclick="openDocModal(\'foreach\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View foreach cursor streaming, buffering, and variable mapping from docs/foreach.md"><span>🔁 Foreach Guide</span></button>';
                } else if ((f.name === 'condition' || f.name === 'input_variable' || f.name === 'equals' || f.name === 'max_iterations') && meta.type === 'while') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'while\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View while loop polling, iteration limits, and WHILE_INDEX from docs/while.md"><span>🔄 While Guide</span></button>';
                } else if ((f.name === 'max_threads' || f.name === 'threads' || f.name === 'concurrency') && meta.type === 'parallel') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'parallel\')" class="text-[11px] text-cyan-400 hover:text-cyan-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View parallel execution, worker thread pool, and join barrier from docs/parallel.md"><span>⚡ Parallel Guide</span></button>';
                } else if ((f.name === 'condition' || f.name === 'input_variable' || f.name === 'equals' || f.name === 'id') && meta.type === 'if') {
                    labelExtra = '<button type="button" onclick="openDocModal(\'if\')" class="text-[11px] text-amber-400 hover:text-amber-300 font-medium underline underline-offset-2 cursor-pointer flex items-center space-x-1" title="View conditional branching, then/else execution, and predicates from docs/if_then_else.md"><span>🔀 If Guide</span></button>';
                }
                div.innerHTML = '<div class="flex justify-between items-center"><label for="' + (f.name === 'db' ? 'db-input-' + f.name : 'attr_' + f.name) + '" class="text-xs font-medium text-slate-300">' + f.label + (f.mandatory ? ' <span class="text-red-400">*</span>' : '') + '</label><div class="flex items-center space-x-2">' + labelExtra + '<span class="text-[10px] text-slate-500">' + (f.description || '') + '</span></div></div>' + inputHtml;
                container.appendChild(div);
            });

            // Populate custom/extra attributes not explicitly defined in meta.fields
            const customContainer = document.getElementById('modal-custom-attrs');
            customContainer.innerHTML = '';
            const availableAttrs = getAvailableAttributesForNode(meta);
            Object.keys(currentValues).forEach(k => {
                if (!recognized.has(k)) {
                    addCustomAttributeRow(k, currentValues[k], availableAttrs);
                }
            });

            const contentBox = document.getElementById('modal-content-container');
            if (meta.has_content) {
                contentBox.classList.remove('hidden');
                document.getElementById('modal-content-label').textContent = meta.content_help || 'Content Body';
            } else {
                contentBox.classList.add('hidden');
                document.getElementById('modal-content-text').value = '';
            }
        }

        function closeNodeModal() {
            document.getElementById('node-modal').classList.add('hidden');
        }

        function submitNodeModal(e) {
            e.preventDefault();
            const form = e.target;
            const nodeId = form.querySelector('#modal-node-id').value;
            const nodeType = form.querySelector('#modal-node-type').value;
            const section = form.querySelector('#modal-node-section').value;
            const contentBox = document.getElementById('modal-content-container');
            const content = !contentBox.classList.contains('hidden')
                ? (form.querySelector('#modal-content-text') ? form.querySelector('#modal-content-text').value : '')
                : '';
            const attrs = {};

            // Allowed predefined catalog fields
            new FormData(form).forEach((val, key) => {
                if (key.startsWith('attr_')) {
                    const attrName = key.replace('attr_', '');
                    if (val.trim() !== '') attrs[attrName] = val;
                }
            });

            // Custom attributes
            form.querySelectorAll('.custom-attr-row').forEach(row => {
                const selectEl = row.querySelector('.custom-attr-key-select');
                const customInput = row.querySelector('.custom-attr-key-input');
                const valEl = row.querySelector('.custom-attr-val');
                if (!selectEl || !valEl) return;
                let k = selectEl.value;
                if (k === '__custom__' && customInput) {
                    k = customInput.value.trim();
                } else {
                    k = k.trim();
                }
                const v = valEl.value;
                if (k !== '') {
                    attrs[k] = v;
                }
            });

            const isEdit = nodeId !== '';
            const parentIdVal = form.querySelector('#modal-parent-node-id') ? form.querySelector('#modal-parent-node-id').value : '';
            const endpoint = isEdit ? '/api/nodes/update' : '/api/nodes/add';
            const body = {
                script_id: currentScriptId,
                node_id: isEdit ? parseInt(nodeId) : 0,
                parent_node_id: parentIdVal !== '' ? parseInt(parentIdVal) : null,
                node_type: nodeType,
                section: section,
                attributes: attrs,
                content: content
            };

            fetch(endpoint, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify(body)
            }).then(r => {
                if (!r.ok) {
                    return r.text().then(t => { throw new Error(t || ('HTTP ' + r.status)); });
                }
                closeNodeModal();
                htmx.trigger(document.body, 'refreshCanvas');
                setTimeout(updatePreview, 100);
            }).catch(err => {
                alert('Save failed: ' + (err.message || err));
            });
        }

        function deleteNode(id) {
            if (!confirm('Remove this step?')) return;
            fetch('/api/nodes/delete?id=' + id, {
                method: 'POST',
                headers: {'X-Requested-With': 'XMLHttpRequest'}
            }).then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                htmx.trigger(document.body, 'refreshCanvas');
                setTimeout(updatePreview, 100);
            }).catch(err => alert('Failed to delete step: ' + (err.message || err)));
        }

        function moveNode(id, dir) {
            fetch('/api/nodes/move?id=' + id + '&dir=' + dir, {
                method: 'POST',
                headers: {'X-Requested-With': 'XMLHttpRequest'}
            }).then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                htmx.trigger(document.body, 'refreshCanvas');
                setTimeout(updatePreview, 100);
            }).catch(err => alert('Failed to move step: ' + (err.message || err)));
        }

        function saveToFileOnDisk() {
            const filename = prompt('Save pipeline XML to file path:', 'scripts.xml');
            if (!filename) return;
            fetch('/api/save_file', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify({script_id: currentScriptId, filename: filename})
            }).then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                return r.json();
            }).then(data => alert(data.message || 'Pipeline saved successfully'))
            .catch(err => alert('Failed to save file: ' + (err.message || err)));
        }

        function downloadActiveXML() {
            fetch('/api/preview?script_id=' + currentScriptId)
                .then(r => r.text())
                .then(xml => {
                    const blob = new Blob([xml], {type: 'application/xml'});
                    const a = document.createElement('a');
                    a.href = URL.createObjectURL(blob);
                    a.download = 'scripts.xml';
                    a.click();
                });
        }

        function copyXMLPreview() {
            const text = document.getElementById('live-xml-preview').textContent;
            navigator.clipboard.writeText(text).then(() => alert('XML copied to clipboard!'));
        }

        // Resizable Live XML Preview Panel
        let isResizingXMLPreview = false;
        let lastXMLPreviewWidth = 384;

        function initXMLPreviewResizer() {
            const resizer = document.getElementById('xml-preview-resizer');
            const panel = document.getElementById('xml-preview-panel');
            const container = document.getElementById('tab-pipeline');
            const widthLabel = document.getElementById('xml-preview-width-label');
            if (!resizer || !panel || !container) return;

            // Restore saved width from localStorage
            const savedWidth = localStorage.getItem('flow_builder_preview_width');
            if (savedWidth) {
                const parsed = parseInt(savedWidth, 10);
                if (!isNaN(parsed) && parsed >= 200) {
                    panel.style.width = parsed + 'px';
                    lastXMLPreviewWidth = parsed;
                }
            }

            // Restore collapsed state if saved
            if (localStorage.getItem('flow_builder_preview_collapsed') === 'true') {
                collapseXMLPreview(true);
            }

            updateXMLPreviewResizer();

            function startResize(e) {
                if (panel.classList.contains('is-collapsed')) {
                    expandXMLPreview();
                }
                isResizingXMLPreview = true;
                document.body.classList.add('resizing-active');
                resizer.classList.add('bg-cyan-500');
                if (widthLabel) {
                    widthLabel.classList.remove('hidden');
                    widthLabel.textContent = panel.offsetWidth + 'px';
                }
                e.preventDefault();
            }

            function doResize(clientX) {
                if (!isResizingXMLPreview) return;
                const containerRect = container.getBoundingClientRect();
                let newWidth = containerRect.right - clientX;
                const minWidth = 200;
                const maxWidth = Math.max(minWidth, containerRect.width - 340);
                newWidth = Math.max(minWidth, Math.min(newWidth, maxWidth));

                panel.style.width = newWidth + 'px';
                lastXMLPreviewWidth = newWidth;
                updateXMLPreviewResizer();
                if (widthLabel) {
                    widthLabel.textContent = Math.round(newWidth) + 'px';
                }
            }

            function stopResize() {
                if (!isResizingXMLPreview) return;
                isResizingXMLPreview = false;
                document.body.classList.remove('resizing-active');
                resizer.classList.remove('bg-cyan-500');
                if (widthLabel) {
                    setTimeout(() => widthLabel.classList.add('hidden'), 800);
                }
                localStorage.setItem('flow_builder_preview_width', panel.offsetWidth);
            }

            // Mouse events
            resizer.addEventListener('mousedown', (e) => startResize(e));
            document.addEventListener('mousemove', (e) => {
                if (isResizingXMLPreview) {
                    doResize(e.clientX);
                }
            });
            document.addEventListener('mouseup', stopResize);

            // Touch events for mobile/tablet
            resizer.addEventListener('touchstart', (e) => {
                if (e.touches && e.touches.length === 1) {
                    startResize(e);
                }
            }, { passive: false });
            document.addEventListener('touchmove', (e) => {
                if (isResizingXMLPreview && e.touches && e.touches.length === 1) {
                    doResize(e.touches[0].clientX);
                }
            });
            document.addEventListener('touchend', stopResize);

            resizer.addEventListener('keydown', (e) => {
                const maxWidth = Math.max(200, container.getBoundingClientRect().width - 340);
                let width = panel.offsetWidth;
                if (e.key === 'ArrowLeft') width += 10;
                else if (e.key === 'ArrowRight') width -= 10;
                else if (e.key === 'Home') width = 200;
                else if (e.key === 'End') width = maxWidth;
                else return;
                e.preventDefault();
                width = Math.max(200, Math.min(width, maxWidth));
                panel.style.width = width + 'px';
                lastXMLPreviewWidth = width;
                localStorage.setItem('flow_builder_preview_width', width);
                updateXMLPreviewResizer();
            });

            resizer.addEventListener('click', (e) => {
                if (e.detail === 0) resetXMLPreviewWidth();
            });

            // Double click to reset to default
            resizer.addEventListener('dblclick', resetXMLPreviewWidth);
        }

        function updateXMLPreviewResizer() {
            const resizer = document.getElementById('xml-preview-resizer');
            const panel = document.getElementById('xml-preview-panel');
            const value = document.getElementById('xml-preview-resize-value');
            if (!resizer || !panel || !value) return;
            const collapsed = panel.classList.contains('is-collapsed');
            resizer.disabled = collapsed;
            resizer.setAttribute('aria-hidden', collapsed ? 'true' : 'false');
            value.textContent = 'Width: ' + Math.round(panel.offsetWidth) + ' pixels';
        }

        function resetXMLPreviewWidth() {
            const panel = document.getElementById('xml-preview-panel');
            if (!panel) return;
            if (panel.classList.contains('is-collapsed')) {
                expandXMLPreview();
            }
            const defaultWidth = 384;
            panel.style.width = defaultWidth + 'px';
            lastXMLPreviewWidth = defaultWidth;
            localStorage.setItem('flow_builder_preview_width', defaultWidth);
            updateXMLPreviewResizer();
        }

        function toggleXMLPreviewCollapse() {
            const panel = document.getElementById('xml-preview-panel');
            if (!panel) return;
            if (panel.classList.contains('is-collapsed')) {
                expandXMLPreview();
            } else {
                collapseXMLPreview(false);
            }
        }

        function collapseXMLPreview(immediate) {
            const panel = document.getElementById('xml-preview-panel');
            const toggleBtn = document.getElementById('xml-preview-toggle-btn');
            const resizer = document.getElementById('xml-preview-resizer');
            if (!panel) return;

            if (panel.offsetWidth > 60) {
                lastXMLPreviewWidth = panel.offsetWidth;
            }
            panel.classList.add('is-collapsed');
            panel.style.width = '42px';
            panel.style.minWidth = '42px';
            const content = document.getElementById('xml-preview-content');
            if (content) content.classList.add('hidden');
            const title = document.getElementById('xml-preview-title');
            if (title) title.classList.add('hidden');
            const copyBtn = document.getElementById('xml-preview-copy-btn');
            if (copyBtn) copyBtn.classList.add('hidden');
            const resetBtn = document.getElementById('xml-preview-reset-btn');
            if (resetBtn) resetBtn.classList.add('hidden');
            if (toggleBtn) {
                toggleBtn.textContent = '◀';
                toggleBtn.title = 'Expand Live XML Preview';
            }
            if (resizer) resizer.classList.add('pointer-events-none', 'opacity-30');
            localStorage.setItem('flow_builder_preview_collapsed', 'true');
            updateXMLPreviewResizer();
        }

        function expandXMLPreview() {
            const panel = document.getElementById('xml-preview-panel');
            const toggleBtn = document.getElementById('xml-preview-toggle-btn');
            const resizer = document.getElementById('xml-preview-resizer');
            if (!panel) return;

            panel.classList.remove('is-collapsed');
            const targetWidth = lastXMLPreviewWidth >= 200 ? lastXMLPreviewWidth : 384;
            panel.style.width = targetWidth + 'px';
            panel.style.minWidth = '200px';
            const content = document.getElementById('xml-preview-content');
            if (content) content.classList.remove('hidden');
            const title = document.getElementById('xml-preview-title');
            if (title) title.classList.remove('hidden');
            const copyBtn = document.getElementById('xml-preview-copy-btn');
            if (copyBtn) copyBtn.classList.remove('hidden');
            const resetBtn = document.getElementById('xml-preview-reset-btn');
            if (resetBtn) resetBtn.classList.remove('hidden');
            if (toggleBtn) {
                toggleBtn.textContent = '▶';
                toggleBtn.title = 'Collapse Live XML Preview';
            }
            if (resizer) resizer.classList.remove('pointer-events-none', 'opacity-30');
            localStorage.setItem('flow_builder_preview_collapsed', 'false');
            updateXMLPreviewResizer();
            updatePreview();
        }


        function saveConfigFile() {
            const content = document.getElementById('config-editor').value;
            fetch('/api/config/save', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify({name: 'CONFIG.xml', content: content})
            }).then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                alert('CONFIG.xml saved successfully!');
            }).catch(err => alert('Failed to save CONFIG.xml: ' + (err.message || err)));
        }

        function saveOptionsFile() {
            const content = document.getElementById('options-editor').value;
            fetch('/api/options/save', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify({name: 'options.xml', content: content})
            }).then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                alert('options.xml saved successfully!');
            }).catch(err => alert('Failed to save options.xml: ' + (err.message || err)));
        }

        function submitNewScript(e) {
            e.preventDefault();
            const name = document.getElementById('new-script-name').value;
            const desc = document.getElementById('new-script-desc').value;
            fetch('/api/scripts/new', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-CSRF-Token': csrfToken
                },
                body: JSON.stringify({name: name, description: desc})
            }).then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                return r.json();
            }).then(sc => {
                window.location.href = '/?script_id=' + sc.id;
            }).catch(err => alert('Failed to create pipeline: ' + (err.message || err)));
        }

        function openCopyScriptModal() {
            const select = document.getElementById('active-script-select');
            let currentName = 'pipeline';
            if (select && select.selectedOptions && select.selectedOptions[0]) {
                currentName = select.selectedOptions[0].text;
            }
            const nameInput = document.getElementById('copy-script-name');
            if (nameInput) {
                nameInput.value = currentName + ' (Copy)';
            }
            document.getElementById('copy-pipeline-modal').classList.remove('hidden');
            setTimeout(function() { if (nameInput) nameInput.focus(); }, 50);
        }

        function submitCopyScript(e) {
            e.preventDefault();
            const newName = document.getElementById('copy-script-name').value.trim();
            fetch('/api/scripts/copy', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-CSRF-Token': csrfToken
                },
                body: JSON.stringify({id: currentScriptId, new_name: newName})
            }).then(function(r) {
                if (!r.ok) return r.text().then(function(t) { throw new Error(t); });
                return r.json();
            }).then(function(res) {
                if (res.script && res.script.id) {
                    window.location.href = '/?script_id=' + res.script.id;
                } else {
                    window.location.reload();
                }
            }).catch(function(err) {
                alert('Failed to copy pipeline: ' + err.message);
            });
        }

        function openImportScriptModal() {
            document.getElementById('import-file-path').value = '';
            document.getElementById('import-script-name').value = '';
            document.getElementById('import-pipeline-modal').classList.remove('hidden');
        }

        function browseForImportFile() {
            openFileBrowser('import-file-path', '.xml');
        }

        function submitImportScript(e) {
            e.preventDefault();
            const filePath = document.getElementById('import-file-path').value.trim();
            const customName = document.getElementById('import-script-name').value.trim();
            if (!filePath) {
                alert('Please select or enter an XML pipeline file path');
                return;
            }
            fetch('/api/scripts/import', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-CSRF-Token': csrfToken
                },
                body: JSON.stringify({file_path: filePath, name: customName})
            }).then(function(r) {
                if (!r.ok) return r.text().then(function(t) { throw new Error(t); });
                return r.json();
            }).then(function(res) {
                if (res.script && res.script.id) {
                    window.location.href = '/?script_id=' + res.script.id;
                } else {
                    window.location.reload();
                }
            }).catch(function(err) {
                alert('Import failed: ' + err.message);
            });
        }

        let scriptIdToDelete = null;

        function openManagePipelinesModal() {
            loadPipelinesList();
            document.getElementById('manage-pipelines-modal').classList.remove('hidden');
        }

        function closeManagePipelinesModal() {
            document.getElementById('manage-pipelines-modal').classList.add('hidden');
        }

        function refreshScriptSelectorOptions(scripts, activeId) {
            const select = document.getElementById('active-script-select');
            if (!select || !Array.isArray(scripts)) return;
            select.innerHTML = '';
            scripts.forEach(sc => {
                const opt = document.createElement('option');
                const id = sc.ID !== undefined ? sc.ID : sc.id;
                const name = sc.Name !== undefined ? sc.Name : sc.name;
                opt.value = id;
                opt.textContent = name;
                if (id === activeId) opt.selected = true;
                select.appendChild(opt);
            });
        }

        function loadPipelinesList() {
            const listEl = document.getElementById('manage-pipelines-list');
            const countEl = document.getElementById('manage-pipelines-count');
            if (!listEl) return;
            listEl.innerHTML = '<div class="p-4 text-center text-xs text-slate-500">Loading loaded pipelines...</div>';

            fetch('/api/scripts/list')
                .then(r => {
                    if (!r.ok) return r.text().then(t => { throw new Error(t); });
                    return r.json();
                })
                .then(scripts => {
                    listEl.innerHTML = '';
                    if (!scripts || scripts.length === 0) {
                        listEl.innerHTML = '<div class="p-4 text-center text-xs text-slate-500">No pipelines loaded.</div>';
                        if (countEl) countEl.textContent = '0 pipelines loaded';
                        return;
                    }
                    if (countEl) countEl.textContent = scripts.length + ' pipeline' + (scripts.length > 1 ? 's' : '') + ' loaded';
                    scripts.forEach(sc => {
                        const id = sc.ID !== undefined ? sc.ID : sc.id;
                        const name = sc.Name !== undefined ? sc.Name : sc.name;
                        const desc = sc.Description !== undefined ? sc.Description : sc.description;
                        const isActive = id === currentScriptId;

                        const item = document.createElement('div');
                        item.className = 'flex items-center justify-between p-3 rounded-lg border ' + 
                            (isActive ? 'border-cyan-600/60 bg-cyan-950/20' : 'border-slate-800 bg-slate-950/60 hover:border-slate-700') + 
                            ' transition';

                        const escapedName = escapeHtml(name || 'Unnamed Pipeline');
                        const jsEscapedName = (name || '').replace(/\\/g, '\\\\').replace(/'/g, "\\'");
                        const escapedDesc = escapeHtml(desc || 'No description');
                        const activeBadge = isActive ? '<span class="text-[10px] px-1.5 py-0.2 bg-cyan-900/60 text-cyan-300 border border-cyan-700/60 rounded font-semibold">Active</span>' : '';
                        const switchBtn = !isActive ? '<button type="button" onclick="window.location.href=\'/?script_id=' + id + '\'" class="px-2.5 py-1 text-xs bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded transition font-medium">Switch To</button>' : '';
                        const icon = isActive ? '⭐' : '📜';
                        const titleColor = isActive ? 'text-cyan-300' : 'text-slate-200';

                        item.innerHTML = 
                            '<div class="flex items-center space-x-3">' +
                                '<span class="text-lg">' + icon + '</span>' +
                                '<div>' +
                                    '<div class="flex items-center space-x-2">' +
                                        '<span class="text-xs font-semibold ' + titleColor + '">' + escapedName + '</span>' +
                                        activeBadge +
                                    '</div>' +
                                    '<p class="text-[11px] text-slate-400 truncate max-w-md">' + escapedDesc + '</p>' +
                                '</div>' +
                            '</div>' +
                            '<div class="flex items-center space-x-2">' +
                                switchBtn +
                                '<button type="button" onclick="confirmDeleteScript(' + id + ', \'' + jsEscapedName + '\')" class="px-2 py-1 text-xs bg-rose-950/40 hover:bg-rose-900/60 text-rose-300 border border-rose-800/50 rounded transition font-medium" title="Delete this pipeline">🗑️ Delete</button>' +
                            '</div>';
                        listEl.appendChild(item);
                    });
                })
                .catch(err => {
                    listEl.innerHTML = '<div class="p-4 text-center text-xs text-rose-400">Failed to load pipelines: ' + err.message + '</div>';
                });
        }

        function confirmDeleteScript(id, name) {
            scriptIdToDelete = id || currentScriptId;
            let currentName = name;
            if (!currentName) {
                const select = document.getElementById('active-script-select');
                if (select && select.selectedOptions && select.selectedOptions[0]) {
                    currentName = select.selectedOptions[0].text;
                }
            }
            currentName = currentName || 'Active Pipeline';
            const nameEl = document.getElementById('delete-pipeline-name');
            if (nameEl) {
                nameEl.textContent = '"' + currentName + '"';
            }
            document.getElementById('delete-pipeline-modal').classList.remove('hidden');
        }

        function submitDeleteScript() {
            const targetId = scriptIdToDelete || currentScriptId;
            fetch('/api/scripts/delete?id=' + targetId, {
                method: 'POST',
                headers: {
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-CSRF-Token': csrfToken
                }
            }).then(function(r) {
                if (!r.ok) return r.text().then(function(t) { throw new Error(t); });
                return r.json();
            }).then(function(res) {
                // If the deleted script was the active script, navigate to next_script_id or root
                if (targetId === currentScriptId || !res.next_script_id) {
                    if (res.next_script_id) {
                        window.location.href = '/?script_id=' + res.next_script_id;
                    } else {
                        window.location.href = '/';
                    }
                } else {
                    // Deleted a non-active script from manage modal: update dropdown and reload manage modal list
                    document.getElementById('delete-pipeline-modal').classList.add('hidden');
                    scriptIdToDelete = null;
                    refreshScriptSelectorOptions(res.remaining, currentScriptId);
                    loadPipelinesList();
                }
            }).catch(function(err) {
                alert('Failed to delete pipeline: ' + err.message);
            });
        }

        function confirmPurgeDatabase() {
            document.getElementById('purge-db-modal').classList.remove('hidden');
        }

        function submitPurgeDatabase() {
            fetch('/api/db/purge', {
                method: 'POST',
                headers: {
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-CSRF-Token': csrfToken
                }
            }).then(function(r) {
                if (!r.ok) return r.text().then(function(t) { throw new Error(t); });
                return r.json();
            }).then(function(res) {
                try { localStorage.removeItem('flow_builder_db_test_statuses'); } catch(e) {}
                alert(res.message || 'Database purged successfully!');
                window.location.href = '/';
            }).catch(function(err) {
                alert('Purge failed: ' + err.message);
            });
        }

        let runnerSource = 'file'; // 'file' or 'builder'
        function setRunnerSource(src) {
            runnerSource = src;
            const btnFile = document.getElementById('source-btn-file');
            const btnBuilder = document.getElementById('source-btn-builder');
            const sourceLabel = document.getElementById('runner-source-label');
            const scriptInput = document.getElementById('runner-script-file');

            if (src === 'builder') {
                btnBuilder.className = 'px-3 py-1 text-xs font-semibold rounded-md transition-colors bg-blue-600 text-white shadow';
                btnFile.className = 'px-3 py-1 text-xs font-semibold rounded-md transition-colors text-slate-400 hover:text-white';
                sourceLabel.textContent = 'source: builder draft';
                sourceLabel.className = 'text-[10px] text-amber-400 font-mono';
                if (!scriptInput.value || scriptInput.value === 'scripts.xml') {
                    scriptInput.value = 'temp_run_script.xml';
                }
            } else {
                btnFile.className = 'px-3 py-1 text-xs font-semibold rounded-md transition-colors bg-blue-600 text-white shadow';
                btnBuilder.className = 'px-3 py-1 text-xs font-semibold rounded-md transition-colors text-slate-400 hover:text-white';
                sourceLabel.textContent = 'source: filesystem';
                sourceLabel.className = 'text-[10px] text-cyan-400 font-mono';
                if (scriptInput.value === 'temp_run_script.xml') {
                    scriptInput.value = 'scripts.xml';
                }
            }
        }

        function syncScriptWithOptionsSelection() {
            const scriptInput = document.getElementById('runner-script-file');
            const optionsInput = document.getElementById('runner-options-file');
            if (!scriptInput || !optionsInput) return;

            const scriptValue = scriptInput.value.trim();
            const optionsValue = optionsInput.value.trim();
            if (!optionsValue) return;

            if (!scriptValue || scriptValue === 'scripts.xml' || scriptValue === 'temp_run_script.xml') {
                scriptInput.value = '';
            }
        }

        function updateOptionsFileUI() {
            const optionsInput = document.getElementById('runner-options-file');
            const formatSelect = document.getElementById('runner-format');
            const formatHint = document.getElementById('runner-format-hint');
            const formatBadge = document.getElementById('runner-format-badge');
            const liveBadge = document.getElementById('runner-live-badge');
            if (!optionsInput || !formatSelect) return;

            const hasOptions = optionsInput.value.trim() !== '';
            if (hasOptions) {
                formatSelect.disabled = true;
                if (formatHint) {
                    formatHint.textContent = 'Controlled by options file';
                    formatHint.className = 'text-[10px] text-amber-400 truncate';
                    formatHint.title = 'Format is specified inside the loaded options XML file';
                }
                if (formatBadge) {
                    formatBadge.textContent = 'from -options';
                    formatBadge.className = 'text-[10px] text-amber-400/80 font-mono';
                }
                if (liveBadge) {
                    liveBadge.textContent = 'Options Configured';
                    liveBadge.className = 'text-[11px] font-normal px-2 py-0.5 rounded bg-amber-500/20 text-amber-300 border border-amber-500/30';
                }
            } else {
                formatSelect.disabled = false;
                if (formatHint) {
                    formatHint.textContent = 'Select format (no options file)';
                    formatHint.className = 'text-[10px] text-slate-500 truncate';
                    formatHint.title = 'Choose CLI output format when running without an options file';
                }
                if (formatBadge) {
                    formatBadge.textContent = '-format';
                    formatBadge.className = 'text-[10px] text-cyan-400 font-mono';
                }
                if (liveBadge) {
                    const fmt = formatSelect.value || 'stream';
                    const fmtLabel = fmt === 'stream' ? 'Live Stream' : fmt.toUpperCase();
                    liveBadge.textContent = fmtLabel;
                    liveBadge.className = 'text-[11px] font-normal px-2 py-0.5 rounded bg-blue-500/20 text-blue-300 border border-blue-500/30';
                }
            }
        }

        document.addEventListener('DOMContentLoaded', function() {
            const optionsInput = document.getElementById('runner-options-file');
            if (optionsInput) {
                optionsInput.addEventListener('change', function() {
                    syncScriptWithOptionsSelection();
                    updateOptionsFileUI();
                });
                optionsInput.addEventListener('input', function() {
                    if (this.value.trim() !== '') {
                        syncScriptWithOptionsSelection();
                    }
                    updateOptionsFileUI();
                });
            }
            const formatSelect = document.getElementById('runner-format');
            if (formatSelect) {
                formatSelect.addEventListener('change', updateOptionsFileUI);
            }
            updateOptionsFileUI();
        });

        let browserTargetInputId = '';
        let browserFilterExt = '.xml';
        let browserCurrentDir = '.';
        let browserLastGoodDir = '.';
        let browserParentDir = '';
        let browseCacheEntries = [];

        function showFileBrowserError(msg) {
            const banner = document.getElementById('file-browser-error');
            const textEl = document.getElementById('file-browser-error-text');
            if (banner && textEl) {
                textEl.textContent = msg;
                banner.classList.remove('hidden');
            }
        }

        function dismissFileBrowserError() {
            const banner = document.getElementById('file-browser-error');
            if (banner) {
                banner.classList.add('hidden');
            }
        }

        function updateFileBrowserUpButton(parentDir, currentDir) {
            const upBtn = document.getElementById('file-browser-up-btn');
            if (!upBtn) return;
            if (parentDir && parentDir !== currentDir) {
                upBtn.disabled = false;
                upBtn.classList.remove('opacity-40', 'cursor-not-allowed');
            } else {
                upBtn.disabled = true;
                upBtn.classList.add('opacity-40', 'cursor-not-allowed');
            }
        }

        function openFileBrowser(targetId, ext) {
            browserTargetInputId = targetId;
            browserFilterExt = ext || '';
            const modal = document.getElementById('file-browser-modal');
            const title = document.getElementById('file-browser-title');
            const subtitle = document.getElementById('file-browser-subtitle');

            if (targetId === 'runner-script-file') {
                title.textContent = 'Select Pipeline Script XML';
                subtitle.textContent = 'Choose an executable pipeline definition (.xml) from the filesystem';
            } else if (targetId === 'runner-config-file') {
                title.textContent = 'Select Config Overrides XML';
                subtitle.textContent = 'Choose a variable / database overrides file (CONFIG.xml)';
            } else if (targetId === 'runner-options-file') {
                title.textContent = 'Select CLI Options XML';
                subtitle.textContent = 'Choose CLI options XML file (options.xml)';
            } else {
                title.textContent = 'Select File';
                subtitle.textContent = 'Choose a file from the filesystem';
            }

            dismissFileBrowserError();
            modal.classList.remove('hidden');
            loadDirectory(browserCurrentDir || browserLastGoodDir || '.');
        }

        function closeFileBrowser() {
            const modal = document.getElementById('file-browser-modal');
            if (modal) modal.classList.add('hidden');
            const filterInput = document.getElementById('file-browser-filter');
            if (filterInput) filterInput.value = '';
            dismissFileBrowserError();
        }

        function loadDirectory(dir) {
            const targetDir = dir || '.';
            const url = '/api/files/browse?dir=' + encodeURIComponent(targetDir) + '&ext=' + encodeURIComponent(browserFilterExt);
            fetch(url)
                .then(async r => {
                    if (!r.ok) {
                        const errText = await r.text();
                        throw new Error(errText || 'Failed to read directory');
                    }
                    return r.json();
                })
                .then(data => {
                    dismissFileBrowserError();
                    browserCurrentDir = data.current_dir;
                    browserLastGoodDir = data.current_dir;
                    browserParentDir = data.parent_dir;
                    document.getElementById('file-browser-current-path').textContent = data.current_dir || '.';
                    updateFileBrowserUpButton(data.parent_dir, data.current_dir);
                    browseCacheEntries = data.entries || [];
                    renderBrowseEntries(browseCacheEntries);
                })
                .catch(err => {
                    const fallbackDir = browserLastGoodDir || '.';
                    browserCurrentDir = fallbackDir;
                    document.getElementById('file-browser-current-path').textContent = fallbackDir;
                    updateFileBrowserUpButton(browserParentDir, fallbackDir);

                    const cleanMsg = (err && err.message) ? err.message.trim() : 'Failed to read directory';
                    showFileBrowserError(cleanMsg + ' — returned to ' + fallbackDir);

                    if (browseCacheEntries && browseCacheEntries.length > 0) {
                        renderBrowseEntries(browseCacheEntries);
                    } else if (targetDir !== '.' && fallbackDir !== '.') {
                        loadDirectory('.');
                    } else {
                        document.getElementById('file-browser-list').innerHTML =
                            '<div class="p-4 text-center text-red-400 text-xs">Error reading directory: ' + escapeHtml(cleanMsg) +
                            '<div class="mt-2 text-slate-400 text-[11px]">Returned to last known good directory: ' + escapeHtml(fallbackDir) + '</div></div>';
                    }
                });
        }

        function browseUp() {
            if (browserParentDir && browserParentDir !== browserCurrentDir) {
                loadDirectory(browserParentDir);
            }
        }

        function refreshFileBrowser() {
            loadDirectory(browserCurrentDir || browserLastGoodDir || '.');
        }

        function filterBrowseResults(query) {
            const q = query.trim().toLowerCase();
            if (!q) {
                renderBrowseEntries(browseCacheEntries);
                return;
            }
            const filtered = browseCacheEntries.filter(e => e.name.toLowerCase().includes(q));
            renderBrowseEntries(filtered);
        }

        function formatBytes(bytes) {
            if (bytes === 0) return '0 B';
            const k = 1024;
            const sizes = ['B', 'KB', 'MB', 'GB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
        }

        function renderBrowseEntries(entries) {
            const listEl = document.getElementById('file-browser-list');
            const countEl = document.getElementById('file-browser-count-text');
            countEl.textContent = entries.length + ' item' + (entries.length === 1 ? '' : 's');

            if (entries.length === 0) {
                listEl.innerHTML = '<div class="p-8 text-center text-slate-500 text-xs">No files or subdirectories found</div>';
                return;
            }

            let html = '<div class="divide-y divide-slate-800/60">';
            entries.forEach(e => {
                const safePath = e.path.replace(/\\/g, '\\\\').replace(/'/g, "\\'");
                if (e.is_dir) {
                    html += '<button type="button" onclick="loadDirectory(\'' + safePath + '\')" class="w-full text-left focus-visible:ring-2 focus-visible:ring-blue-500 p-2 hover:bg-slate-800/70 rounded cursor-pointer flex items-center justify-between text-xs transition group">' +
                        '<span class="flex items-center space-x-2 text-amber-300 font-medium truncate">' +
                            '<span>📁</span>' +
                            '<span class="group-hover:text-amber-200">' + e.name + '</span>' +
                        '</span>' +
                        '<span class="text-[10px] text-slate-500 font-mono">DIR</span>' +
                    '</button>';
                } else {
                    html += '<button type="button" onclick="selectFileFromBrowser(\'' + safePath + '\')" class="w-full text-left focus-visible:ring-2 focus-visible:ring-blue-500 p-2 hover:bg-blue-600/20 hover:border-blue-500/40 border border-transparent rounded cursor-pointer flex items-center justify-between text-xs transition group">' +
                        '<span class="flex items-center space-x-2 text-slate-200 font-mono truncate">' +
                            '<span class="text-emerald-400">📄</span>' +
                            '<span class="group-hover:text-cyan-300 font-medium">' + e.name + '</span>' +
                        '</span>' +
                        '<span class="flex items-center space-x-3 text-[10px] text-slate-400 font-mono">' +
                            '<span>' + formatBytes(e.size) + '</span>' +
                            '<span class="px-2 py-0.5 rounded bg-blue-600/70 text-white group-hover:bg-blue-500 text-[10px]">Select</span>' +
                        '</span>' +
                    '</button>';
                }
            });
            html += '</div>';
            listEl.innerHTML = html;
        }

        function selectFileFromBrowser(filePath) {
            if (browserTargetInputId) {
                const target = document.getElementById(browserTargetInputId);
                if (target) {
                    target.value = filePath;
                    if (browserTargetInputId === 'runner-script-file') {
                        setRunnerSource('file');
                    }
                    if (browserTargetInputId === 'runner-options-file') {
                        syncScriptWithOptionsSelection();
                        updateOptionsFileUI();
                    }
                    if (browserTargetInputId === 'import-file-path') {
                        const nameInput = document.getElementById('import-script-name');
                        if (nameInput && !nameInput.value.trim()) {
                            const parts = filePath.replace(/\\/g, '/').split('/');
                            const fileName = parts[parts.length - 1];
                            const baseName = fileName.replace(/\.[^/.]+$/, '');
                            nameInput.placeholder = baseName;
                        }
                    }
                }
            }
            closeFileBrowser();
        }

        function populateQuickFilesList() {
            fetch('/api/files/quick?ext=.xml')
                .then(r => r.json())
                .then(files => {
                    const dl = document.getElementById('quick-xml-files');
                    if (dl && Array.isArray(files)) {
                        dl.innerHTML = '';
                        files.forEach(f => {
                            const opt = document.createElement('option');
                            opt.value = f;
                            dl.appendChild(opt);
                        });
                    }
                })
                .catch(() => {});
        }

        function escapeHtml(str) {
            if (!str) return '';
            return String(str)
                .replace(/&/g, '&amp;')
                .replace(/</g, '&lt;')
                .replace(/>/g, '&gt;')
                .replace(/"/g, '&quot;');
        }

        function handleNodeEvent(evt, nodeStartTimes, tbody) {
            const evtType = (evt.event_type || '').toLowerCase().replace(/_/g, '.');
            if (evtType === 'run.started' || evtType === 'run.finished') {
                return;
            }
            const nodeId = evt.node_id || evt.execution_id || 'unknown';
            const rowId = 'node-row-' + nodeId.replace(/[^a-zA-Z0-9_-]/g, '_');

            if (evtType === 'node.started') {
                nodeStartTimes[nodeId] = Date.now();
                let row = document.getElementById(rowId);
                if (!row) {
                    row = document.createElement('tr');
                    row.id = rowId;
                    row.className = 'hover:bg-slate-800/40 transition-colors';
                    tbody.appendChild(row);
                }
                row.innerHTML =
                    '<td class="p-2.5 font-bold text-white flex items-center space-x-1.5">' +
                        '<span class="text-xs">⚡</span>' +
                        '<span>' + escapeHtml(nodeId) + '</span>' +
                    '</td>' +
                    '<td class="p-2.5 text-slate-400">' +
                        '<span class="px-2 py-0.5 rounded text-[10px] bg-slate-800 border border-slate-700 uppercase font-mono">' + escapeHtml(evt.kind || 'node') + '</span>' +
                    '</td>' +
                    '<td class="p-2.5" id="' + rowId + '-status">' +
                        '<span class="px-2 py-0.5 rounded text-[10px] bg-amber-500/20 text-amber-400 border border-amber-500/30 animate-pulse font-semibold">RUNNING</span>' +
                    '</td>' +
                    '<td class="p-2.5 text-slate-500" id="' + rowId + '-rc">-</td>' +
                    '<td class="p-2.5 text-slate-400 font-mono" id="' + rowId + '-dur">running...</td>' +
                    '<td class="p-2.5 text-slate-400 truncate max-w-xs font-mono text-[10px]" id="' + rowId + '-out">Executing operation...</td>';
                return;
            }

            if (evtType === 'node.finished') {
                let row = document.getElementById(rowId);
                if (!row) {
                    row = document.createElement('tr');
                    row.id = rowId;
                    row.className = 'hover:bg-slate-800/40 transition-colors';
                    tbody.appendChild(row);
                    row.innerHTML =
                        '<td class="p-2.5 font-bold text-white flex items-center space-x-1.5">' +
                            '<span class="text-xs">⚡</span>' +
                            '<span>' + escapeHtml(nodeId) + '</span>' +
                        '</td>' +
                        '<td class="p-2.5 text-slate-400">' +
                            '<span class="px-2 py-0.5 rounded text-[10px] bg-slate-800 border border-slate-700 uppercase font-mono">' + escapeHtml(evt.kind || 'node') + '</span>' +
                        '</td>' +
                        '<td class="p-2.5" id="' + rowId + '-status"></td>' +
                        '<td class="p-2.5" id="' + rowId + '-rc"></td>' +
                        '<td class="p-2.5 font-mono" id="' + rowId + '-dur"></td>' +
                        '<td class="p-2.5 truncate max-w-xs font-mono text-[10px]" id="' + rowId + '-out"></td>';
                }
                const isSuccess = evt.status === 'succeeded' || evt.status === 'success';
                const statusCell = document.getElementById(rowId + '-status');
                const rcCell = document.getElementById(rowId + '-rc');
                const durCell = document.getElementById(rowId + '-dur');
                const outCell = document.getElementById(rowId + '-out');

                if (statusCell) {
                    statusCell.innerHTML = isSuccess
                        ? '<span class="px-2 py-0.5 rounded text-[10px] bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 font-semibold">SUCCEEDED</span>'
                        : '<span class="px-2 py-0.5 rounded text-[10px] bg-red-500/20 text-red-400 border border-red-500/30 font-semibold">FAILED</span>';
                }
                if (rcCell) {
                    rcCell.className = isSuccess ? 'p-2.5 text-emerald-400 font-bold' : 'p-2.5 text-red-400 font-bold';
                    rcCell.textContent = isSuccess ? '0' : '1';
                }
                if (durCell) {
                    const sTime = nodeStartTimes[nodeId];
                    if (sTime) {
                        const durMs = Date.now() - sTime;
                        durCell.textContent = durMs < 1000 ? durMs + 'ms' : (durMs / 1000).toFixed(2) + 's';
                    } else {
                        durCell.textContent = '0ms';
                    }
                }
                if (outCell) {
                    if (!isSuccess && evt.error) {
                        outCell.className = 'p-2.5 text-red-400 truncate max-w-xs font-mono text-[10px]';
                        outCell.title = evt.error;
                        outCell.textContent = evt.error;
                    } else {
                        outCell.className = 'p-2.5 text-slate-300 truncate max-w-xs font-mono text-[10px]';
                        const parts = [];
                        if (evt.rows_read) parts.push('Read: ' + Number(evt.rows_read).toLocaleString());
                        if (evt.rows_written) parts.push('Written: ' + Number(evt.rows_written).toLocaleString());
                        if (evt.rows_affected) parts.push('Affected: ' + Number(evt.rows_affected).toLocaleString());
                        const summary = parts.length > 0 ? parts.join(' | ') : 'Completed successfully';
                        outCell.textContent = summary;
                        outCell.title = summary;
                    }
                }
            }
        }

        function updatePreflightUI(checked) {
            const preflightCheckbox = document.getElementById('runner-preflight');
            if (preflightCheckbox && preflightCheckbox.checked !== checked) {
                preflightCheckbox.checked = checked;
            }
            const execBtn = document.getElementById('execute-btn');
            if (!execBtn) return;
            if (checked) {
                execBtn.className = 'px-5 py-2 text-xs font-bold bg-amber-600 hover:bg-amber-500 text-white rounded-lg transition shadow flex items-center space-x-1.5 cursor-pointer';
                execBtn.innerHTML = '<span>⚡ Run Preflight Only</span>';
            } else {
                execBtn.className = 'px-5 py-2 text-xs font-bold bg-emerald-600 hover:bg-emerald-500 text-white rounded-lg transition shadow flex items-center space-x-1.5 cursor-pointer';
                execBtn.innerHTML = '<span>▶ Run Execution</span>';
            }
        }

        let eventSource = null;
        function startPipelineExecution(forcePreflight) {
            const scriptInput = document.getElementById('runner-script-file');
            const scriptFile = scriptInput ? scriptInput.value.trim() : '';
            const configFile = document.getElementById('runner-config-file').value.trim();
            const optionsFile = document.getElementById('runner-options-file').value.trim();
            const formatSelect = document.getElementById('runner-format');
            const selectedFormat = (formatSelect && !formatSelect.disabled) ? formatSelect.value : (formatSelect ? formatSelect.value : 'stream');
            const preflightCheckbox = document.getElementById('runner-preflight');
            const isPreflight = (typeof forcePreflight === 'boolean') ? forcePreflight : (preflightCheckbox ? preflightCheckbox.checked : false);
            if (preflightCheckbox && typeof forcePreflight === 'boolean') {
                preflightCheckbox.checked = forcePreflight;
                updatePreflightUI(forcePreflight);
            }
            const nodeOutputCheckbox = document.getElementById('runner-node-output');
            const isNodeOutput = nodeOutputCheckbox ? nodeOutputCheckbox.checked : false;
            const term = document.getElementById('terminal-log');
            const tbody = document.getElementById('execution-results-body');
            const statusInd = document.getElementById('status-indicator');
            const statusText = document.getElementById('status-text');
            const timerEl = document.getElementById('status-timer');

            const shouldIncludeScript = runnerSource === 'builder' || scriptFile !== '' || optionsFile === '';

            term.textContent = '';
            tbody.innerHTML = '';
            statusInd.className = 'h-2.5 w-2.5 rounded-full bg-amber-400 animate-ping';
            statusText.textContent = isPreflight ? 'Preflight execution in progress...' : 'Execution in progress...';
            const startTime = Date.now();
            const nodeStartTimes = {};
            const timerInterval = setInterval(() => {
                const diff = (Date.now() - startTime) / 1000;
                timerEl.textContent = diff.toFixed(3) + 's';
            }, 100);

            if (eventSource) eventSource.close();

            let url = '/api/execute/stream?source=' + encodeURIComponent(runnerSource) +
                        '&script_id=' + currentScriptId +
                        '&config=' + encodeURIComponent(configFile) +
                        '&options=' + encodeURIComponent(optionsFile);
            if (optionsFile === '') {
                url += '&format=' + encodeURIComponent(selectedFormat);
            }
            if (isPreflight) {
                url += '&preflight=true';
            }
            if (isNodeOutput) {
                url += '&node_output=true';
            }
            if (shouldIncludeScript) {
                url += '&file=' + encodeURIComponent(scriptFile || (runnerSource === 'builder' ? 'temp_run_script.xml' : 'scripts.xml'));
            }
            eventSource = new EventSource(url);

            eventSource.onmessage = function(e) {
                const data = JSON.parse(e.data);
                if (data.type === 'log') {
                    term.textContent += data.message + '\n';
                    term.scrollTop = term.scrollHeight;
                } else if (data.type === 'node_event') {
                    handleNodeEvent(data, nodeStartTimes, tbody);
                } else if (data.type === 'done') {
                    clearInterval(timerInterval);
                    eventSource.close();
                    if (tbody.children.length === 0) {
                        const fmtMsg = (optionsFile === '' && selectedFormat !== 'stream') ? (' (format: ' + escapeHtml(selectedFormat) + ')') : '';
                        tbody.innerHTML = '<tr><td colspan="6" class="p-4 text-center text-slate-500">' +
                            (data.error ? ((isPreflight ? 'Preflight stopped: ' : 'Execution stopped: ') + escapeHtml(data.error)) : ((isPreflight ? 'Preflight' : 'Execution') + ' completed' + fmtMsg + '. See Console Stream Logs below.')) +
                            '</td></tr>';
                    }
                    if (data.status === 'SUCCESS') {
                        statusInd.className = 'h-2.5 w-2.5 rounded-full bg-emerald-500';
                        statusText.textContent = (isPreflight ? 'Preflight Finished Successfully (' : 'Execution Finished Successfully (') + data.duration + ')';
                    } else {
                        statusInd.className = 'h-2.5 w-2.5 rounded-full bg-red-500';
                        statusText.textContent = (isPreflight ? 'Preflight Failed: ' : 'Execution Failed: ') + (data.error || 'Error');
                    }
                }
            };
            eventSource.onerror = function() {
                clearInterval(timerInterval);
                statusInd.className = 'h-2.5 w-2.5 rounded-full bg-red-500';
                statusText.textContent = 'Connection closed or lost.';
                if (eventSource) eventSource.close();
            };
        }

        function setTheme(theme) {
            document.documentElement.setAttribute('data-theme', theme);
            localStorage.setItem('flow_builder_theme', theme);
            const sel = document.getElementById('theme-selector');
            if (sel) sel.value = theme;
        }

        function loadSavedTheme() {
            const saved = localStorage.getItem('flow_builder_theme') || 'slate';
            setTheme(saved);
        }

        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') {
                const compModal = document.getElementById('component-docs-modal');
                if (compModal && !compModal.classList.contains('hidden')) {
                    closeDocModal();
                    return;
                }
                const httpModal = document.getElementById('http-docs-modal');
                if (httpModal && !httpModal.classList.contains('hidden')) {
                    closeHttpDocsModal();
                    return;
                }
                // If it's an XML snippet for kafka
                if (text.startsWith('<kafka') || text.includes('<kafka')) {
                    const kafkaTagMatch = text.match(/<kafka\b([^>]*)(?:\/>|>([\s\S]*?)<\/kafka>)/i);
                    const attrPart = kafkaTagMatch ? kafkaTagMatch[1] : text;
                    const kafkaAttrs = ['id', 'operation', 'brokers', 'topic', 'group', 'start_offset', 'commit_offsets', 'input_variable', 'output_variable', 'db', 'target_table', 'timeout', 'idle_timeout', 'max_messages', 'max_message_bytes', 'max_batch_bytes', 'tls', 'tls_ca_file', 'tls_cert_file', 'tls_key_file', 'tls_server_name', 'sasl_mechanism', 'sasl_username', 'sasl_password'];
                    kafkaAttrs.forEach(attrName => {
                        const m = attrPart.match(new RegExp('\\b' + attrName + '="([^"]*)"'));
                        if (m) {
                            const el = document.querySelector('#modal-fields-container [name="attr_' + attrName + '"]') ||
                                       document.querySelector('#modal-fields-container [id="db-input-' + attrName + '"]');
                            if (el && (attrName !== 'id' || !el.value)) {
                                el.value = m[1];
                            }
                        }
                    });
                    if (kafkaTagMatch && kafkaTagMatch[2] && kafkaTagMatch[2].trim()) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = kafkaTagMatch[2].trim();
                        }
                    }
                    closeDocModal();
                    return;
                }
                const docsModal = document.getElementById('db-docs-modal');
                if (docsModal && !docsModal.classList.contains('hidden')) {
                    closeDbDocsModal();
                    return;
                }
                closeFileBrowser();
                closeNodeModal();
                closeComponentPicker();
                closeDatabaseModal();
            }
        });

        function highlightSectionNav(secKey) {
            const sections = ['variables', 'databases', 'preflight', 'flow'];
            sections.forEach(function(s) {
                const link = document.getElementById('nav-section-' + s);
                if (!link) return;
                if (s === secKey) {
                    link.className = 'section-nav-link px-2.5 py-1 bg-blue-900/60 text-blue-300 font-semibold rounded border border-blue-500/80 shadow-sm transition';
                } else {
                    link.className = 'section-nav-link px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700 transition';
                }
            });
        }

        let isProgrammaticScroll = false;
        let programmaticScrollTimer = null;

        function navigateToSection(secKey, e) {
            if (e && e.preventDefault) e.preventDefault();
            const target = document.getElementById('section-' + secKey);
            const canvas = document.getElementById('canvas-content');
            if (target && canvas) {
                isProgrammaticScroll = true;
                clearTimeout(programmaticScrollTimer);
                const targetRect = target.getBoundingClientRect();
                const canvasRect = canvas.getBoundingClientRect();
                const scrollDelta = targetRect.top - canvasRect.top - 16;
                canvas.scrollBy({ top: scrollDelta, behavior: 'smooth' });
                programmaticScrollTimer = setTimeout(function() {
                    isProgrammaticScroll = false;
                }, 600);
            }
            if (window.history && window.history.pushState) {
                window.history.pushState(null, null, '#section-' + secKey);
            } else {
                window.location.hash = '#section-' + secKey;
            }
            highlightSectionNav(secKey);
        }

        function updateActiveSectionFromScroll() {
            if (isProgrammaticScroll) return;
            const canvas = document.getElementById('canvas-content');
            if (!canvas) return;

            const sections = ['variables', 'databases', 'preflight', 'flow'];
            const canvasRect = canvas.getBoundingClientRect();

            // If scrolled near bottom of canvas, activate the last section (flow)
            if (canvas.scrollHeight - canvas.scrollTop - canvas.clientHeight < 40) {
                highlightSectionNav('flow');
                return;
            }

            let active = 'variables';
            for (let i = 0; i < sections.length; i++) {
                const s = sections[i];
                const el = document.getElementById('section-' + s);
                if (el) {
                    const elRect = el.getBoundingClientRect();
                    if (elRect.top - canvasRect.top <= 140) {
                        active = s;
                    }
                }
            }
            highlightSectionNav(active);
        }

        let savedDatabasesList = [];
        let savedDbTestStatuses = {};
        try {
            const cachedTestStatuses = localStorage.getItem('flow_builder_db_test_statuses');
            if (cachedTestStatuses) savedDbTestStatuses = JSON.parse(cachedTestStatuses) || {};
        } catch(e) {}

        const DRIVER_PLACEHOLDERS = {
            postgres: 'postgresql://username@localhost:5432/dbname?sslmode=disable',
            sqlserver: 'sqlserver://username@localhost:1433?database=dbname',
            azuresql: 'sqlserver://server.database.windows.net?database=dbname&fedauth=ActiveDirectoryIntegrated&encrypt=true',
            mysql: 'username@tcp(localhost:3306)/dbname?parseTime=true',
            sqlite: './flow_builder.db',
            oracle: 'oracle://username@localhost:1521/service_name',
            hdfs: 'hdfs://nn1.corp:8020,nn2.corp:8020/warehouse?user=etl',
            webhdfs: 'https://knox.corp:8443/gateway/default/webhdfs/v1/warehouse?auth=spnego&spn=HTTP/knox.corp',
            swebhdfs: 'https://namenode.corp:9871/webhdfs/v1?user=etl',
            httpfs: 'http://httpfs.corp:14000/webhdfs/v1?user=etl',
            hive: 'hive://etl_user@hiveserver.corp:10000/analytics?auth=LDAP&tls=true',
            hive2: 'hive://etl_user@hiveserver.corp:10000/analytics?auth=LDAP&tls=true',
            impala: 'hive://etl_user@impala.corp:21050/analytics?auth=NOSASL',
            sparksql: 'hive://etl_user@spark-thrift.corp:10000/analytics',
            trino: 'http://etl_user@trino.corp:8080?catalog=hive&schema=analytics'
        };

        function updateDriverPlaceholder(driver) {
            const hint = DRIVER_PLACEHOLDERS[driver] || '';
            const textarea = document.getElementById('db-conn-str');
            const hintEl = document.getElementById('db-conn-hint');
            if (textarea && !textarea.value) textarea.placeholder = hint;
            if (hintEl) hintEl.textContent = 'Example: ' + hint;
        }

        function loadSavedDatabases() {
            fetch('/api/settings/databases')
                .then(r => r.json())
                .then(dbs => {
                    savedDatabasesList = dbs || [];
                    renderSavedDatabasesTable(savedDatabasesList);
                })
                .catch(err => {
                    console.error('Failed to load saved databases:', err);
                });
        }

        function renderSavedDatabasesTable(dbs) {
            const badge = document.getElementById('saved-db-count-badge');
            if (badge) badge.textContent = dbs.length + (dbs.length === 1 ? ' Saved' : ' Saved');

            const tbody = document.getElementById('saved-databases-tbody');
            if (!tbody) return;

            if (dbs.length === 0) {
                tbody.innerHTML = '<tr>' +
                    '<td colspan="5" class="p-8 text-center text-slate-500">' +
                        '<div class="flex flex-col items-center justify-center space-y-2">' +
                            '<span class="text-2xl">🗄️</span>' +
                            '<span class="font-medium">No saved database connections yet.</span>' +
                            '<span class="text-xs text-slate-500">Add a connection profile to query audit tables (<code class="text-cyan-400">pipeline_runs</code>, <code class="text-cyan-400">pipeline_events</code>).</span>' +
                            '<button type="button" onclick="openAddDatabaseModal()" class="mt-2 px-3 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded transition cursor-pointer">➕ Add Connection</button>' +
                        '</div>' +
                    '</td>' +
                '</tr>';
                return;
            }

            tbody.innerHTML = dbs.map(function(db) {
                var driverBadgeColors = {
                    postgres: 'bg-indigo-950/80 text-indigo-300 border-indigo-700/60',
                    sqlserver: 'bg-red-950/80 text-red-300 border-red-700/60',
                    azuresql: 'bg-cyan-950/80 text-cyan-300 border-cyan-700/60',
                    mysql: 'bg-amber-950/80 text-amber-300 border-amber-700/60',
                    sqlite: 'bg-emerald-950/80 text-emerald-300 border-emerald-700/60',
                    oracle: 'bg-rose-950/80 text-rose-300 border-rose-700/60'
                };
                var testStatus = savedDbTestStatuses[db.id];
                var badgeClass = driverBadgeColors[db.driver] || 'bg-slate-800 text-slate-300 border-slate-700';
                var badgeTitle = 'Driver: ' + db.driver;

                if (testStatus) {
                    if (testStatus.success) {
                        badgeClass = 'bg-emerald-950/80 text-emerald-300 border-emerald-700/60';
                        badgeTitle = 'Verified connection (' + (testStatus.latency ? testStatus.latency + 'ms' : 'connected') + ')';
                    } else {
                        badgeClass = 'bg-rose-950/80 text-rose-300 border-rose-700/60';
                        badgeTitle = 'Connection test failed: ' + (testStatus.error || 'unreachable');
                    }
                }

                var statusClass = 'hidden text-[10px] text-right mt-1';
                var statusText = '';
                var statusTitle = '';
                if (testStatus) {
                    if (testStatus.success) {
                        statusClass = 'text-[10px] text-right mt-1 text-emerald-400 font-medium';
                        statusText = '✓ ' + (testStatus.latency ? testStatus.latency + 'ms' : 'Connected');
                        statusTitle = 'Connected successfully';
                    } else {
                        statusClass = 'text-[10px] text-right mt-1 text-rose-400 font-medium';
                        statusText = '✕ Ping failed';
                        statusTitle = testStatus.error || 'Connection failed';
                    }
                }

                return '<tr class="hover:bg-slate-950/40 transition-colors">' +
                    '<td class="p-3">' +
                        '<div class="font-semibold text-slate-200 text-xs">' + escapeHtml(db.name) + '</div>' +
                    '</td>' +
                    '<td class="p-3">' +
                        '<span id="driver-badge-' + db.id + '" class="px-2 py-0.5 rounded text-[10px] font-mono border ' + badgeClass + '" title="' + escapeHtml(badgeTitle) + '">' + escapeHtml(db.driver) + '</span>' +
                    '</td>' +
                    '<td class="p-3">' +
                        '<div class="flex items-center space-x-2 font-mono text-[11px] text-slate-300">' +
                            '<span id="dsn-display-' + db.id + '" data-full="' + escapeHtml(db.connection_string) + '" class="max-w-md truncate">' + escapeHtml(maskDSN(db.connection_string)) + '</span>' +
                            '<button type="button" onclick="toggleDSNVisibility(' + db.id + ')" class="text-slate-500 hover:text-slate-300 text-xs cursor-pointer" title="Toggle visibility">👁️</button>' +
                        '</div>' +
                    '</td>' +
                    '<td class="p-3 text-slate-400 text-xs">' +
                        escapeHtml(db.description || '—') +
                    '</td>' +
                    '<td class="p-3 text-right">' +
                        '<div class="flex items-center justify-end space-x-1.5">' +
                            '<button type="button" onclick="testSavedDatabase(' + db.id + ')" id="test-btn-' + db.id + '" class="px-2 py-1 text-[11px] font-semibold bg-slate-800 hover:bg-slate-700 text-cyan-300 border border-slate-700 rounded transition cursor-pointer" title="Test Connection Ping">' +
                                '⚡ Test' +
                            '</button>' +
                            '<button type="button" onclick="openEditDatabaseModal(' + db.id + ')" class="px-2 py-1 text-[11px] font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded transition cursor-pointer" title="Edit Connection">' +
                                '✏️ Edit' +
                            '</button>' +
                            '<button type="button" onclick="deleteSavedDatabase(' + db.id + ', \'' + escapeHtml(db.name) + '\')" class="px-2 py-1 text-[11px] font-semibold bg-rose-950/40 hover:bg-rose-900/60 text-rose-300 border border-rose-800/50 rounded transition cursor-pointer" title="Delete Connection">' +
                                '🗑️' +
                            '</button>' +
                        '</div>' +
                        '<div id="test-status-' + db.id + '" class="' + statusClass + '" title="' + escapeHtml(statusTitle) + '">' + escapeHtml(statusText) + '</div>' +
                    '</td>' +
                '</tr>';
            }).join('');
        }

        function maskDSN(dsn) {
            if (!dsn) return '';
            if (dsn.length <= 15) return dsn;
            return dsn.substring(0, 10) + '••••••••' + dsn.substring(dsn.length - 6);
        }

        function toggleDSNVisibility(id) {
            const el = document.getElementById('dsn-display-' + id);
            if (!el) return;
            const full = el.getAttribute('data-full');
            if (el.textContent === full) {
                el.textContent = maskDSN(full);
            } else {
                el.textContent = full;
            }
        }

        function openAddDatabaseModal() {
            document.getElementById('database-modal-title').textContent = 'Add Database Connection';
            document.getElementById('db-conn-id').value = '';
            document.getElementById('db-conn-name').value = '';
            document.getElementById('db-conn-driver').value = 'postgres';
            document.getElementById('db-conn-str').value = '';
            document.getElementById('db-conn-desc').value = '';
            document.getElementById('db-conn-max-open').value = '10';
            document.getElementById('db-conn-max-idle').value = '5';
            document.getElementById('db-test-result').classList.add('hidden');
            updateDriverPlaceholder('postgres');
            document.getElementById('database-modal').classList.remove('hidden');
        }

        function openEditDatabaseModal(id) {
            const db = savedDatabasesList.find(d => d.id === id);
            if (!db) return;
            document.getElementById('database-modal-title').textContent = 'Edit Database Connection';
            document.getElementById('db-conn-id').value = String(db.id);
            document.getElementById('db-conn-name').value = db.name;
            document.getElementById('db-conn-driver').value = db.driver;
            document.getElementById('db-conn-str').value = db.connection_string;
            document.getElementById('db-conn-desc').value = db.description || '';
            document.getElementById('db-conn-max-open').value = String(db.max_open_conns || 10);
            document.getElementById('db-conn-max-idle').value = String(db.max_idle_conns || 5);
            document.getElementById('db-test-result').classList.add('hidden');
            updateDriverPlaceholder(db.driver);
            document.getElementById('database-modal').classList.remove('hidden');
        }

        function closeDatabaseModal() {
            document.getElementById('database-modal').classList.add('hidden');
        }

        // ==========================================
        // DATABASE CONNECTION STRINGS DOCS MODAL
        // ==========================================
        let dbDocsRawContent = '';
        let dbDocsLoaded = false;

        function getModalCurrentDriver() {
            const driverField = document.querySelector('#modal-fields-container [name="attr_driver"]');
            if (driverField && driverField.value) return driverField.value;
            const dbModal = document.getElementById('database-modal');
            if (dbModal && !dbModal.classList.contains('hidden')) {
                const dbSelect = document.getElementById('db-conn-driver');
                if (dbSelect && dbSelect.value) return dbSelect.value;
            }
            return '';
        }

        function openDbDocsModal(preferredDriver) {
            const modal = document.getElementById('db-docs-modal');
            if (!modal) return;
            modal.classList.remove('hidden');

            if (!dbDocsLoaded) {
                document.getElementById('db-docs-loading').classList.remove('hidden');
                document.getElementById('db-docs-body').classList.add('hidden');
                fetch('/api/docs/connection-strings')
                    .then(res => {
                        if (!res.ok) throw new Error('HTTP ' + res.status);
                        return res.json();
                    })
                    .then(data => {
                        dbDocsRawContent = data.content || '';
                        const html = renderMarkdownToHtml(dbDocsRawContent);
                        const body = document.getElementById('db-docs-body');
                        body.innerHTML = html;
                        document.getElementById('db-docs-loading').classList.add('hidden');
                        body.classList.remove('hidden');
                        dbDocsLoaded = true;
                        if (preferredDriver) {
                            setTimeout(() => jumpToDbSection(preferredDriver), 150);
                        }
                    })
                    .catch(err => {
                        document.getElementById('db-docs-loading').innerHTML =
                            '<div class="text-rose-400 p-4 border border-rose-900/50 rounded bg-rose-950/20">Failed to load documentation: ' + escapeHtml(err.message) + '</div>';
                    });
            } else {
                if (preferredDriver) {
                    setTimeout(() => jumpToDbSection(preferredDriver), 50);
                }
            }
        }

        function closeDbDocsModal() {
            const modal = document.getElementById('db-docs-modal');
            if (modal) modal.classList.add('hidden');
        }

        function jumpToDbSection(driver) {
            if (!driver) return;
            driver = driver.toLowerCase().trim();
            const filterInput = document.getElementById('db-docs-filter');
            if (filterInput && filterInput.value) {
                clearDbDocsFilter();
            }
            const map = {
                'postgres': 'sec-3-postgresql',
                'postgresql': 'sec-3-postgresql',
                'mysql': 'sec-4-mysql-mariadb',
                'mariadb': 'sec-4-mysql-mariadb',
                'sqlserver': 'sec-5-microsoft-sql-server-azure-sql',
                'mssql': 'sec-5-microsoft-sql-server-azure-sql',
                'azuresql': 'sec-microsoft-entra-id-azure-ad-connection-examples',
                'azure': 'sec-microsoft-entra-id-azure-ad-connection-examples',
                'azuread': 'sec-microsoft-entra-id-azure-ad-connection-examples',
                'entra': 'sec-microsoft-entra-id-azure-ad-connection-examples',
                'sqlite': 'sec-6-sqlite',
                'sqlite3': 'sec-6-sqlite',
                'oracle': 'sec-7-oracle-database',
                'ora': 'sec-7-oracle-database',
                'godror': 'sec-7-oracle-database',
                'kv': 'sec-8-key-value-storage-engines',
                'redis': 'sec-redis-valkey',
                'valkey': 'sec-redis-valkey',
                'bbolt': 'sec-bbolt-embedded-kv',
                'badger': 'sec-badgerdb-embedded-lsm-tree-kv',
                'etcd': 'sec-etcd-distributed-kv-v3',
                'hadoop': 'sec-9-hadoop-big-data-storage-sql-engines-flow-v1-4-8',
                'hdfs': 'sec-9-1-native-hdfs-rpc-driver-hdfs',
                'webhdfs': 'sec-9-2-webhdfs-httpfs-apache-knox-driver-webhdfs-swebhdfs-httpfs',
                'swebhdfs': 'sec-9-2-webhdfs-httpfs-apache-knox-driver-webhdfs-swebhdfs-httpfs',
                'httpfs': 'sec-9-2-webhdfs-httpfs-apache-knox-driver-webhdfs-swebhdfs-httpfs',
                'hive': 'sec-9-3-apache-hive-spark-sql-thrift-server-impala-driver-hive-hive2-impala-sparksql',
                'hive2': 'sec-9-3-apache-hive-spark-sql-thrift-server-impala-driver-hive-hive2-impala-sparksql',
                'impala': 'sec-9-3-apache-hive-spark-sql-thrift-server-impala-driver-hive-hive2-impala-sparksql',
                'sparksql': 'sec-9-3-apache-hive-spark-sql-thrift-server-impala-driver-hive-hive2-impala-sparksql',
                'trino': 'sec-9-4-trino-driver-trino'
            };
            const targetId = map[driver] || ('sec-' + driver);
            const container = document.getElementById('db-docs-body');
            let targetEl = container ? container.querySelector('[id="' + targetId + '"]') : document.getElementById(targetId);
            if (!targetEl && container) {
                const fallbackKeywords = {
                    'sqlserver': 'microsoft sql server',
                    'mssql': 'microsoft sql server',
                    'azuresql': 'entra id',
                    'azure': 'entra id',
                    'entra': 'entra id',
                    'kv': 'key-value',
                    'hadoop': 'hadoop'
                };
                const needle = fallbackKeywords[driver] || driver;
                const headings = container.querySelectorAll('h2, h3');
                for (let i = 0; i < headings.length; i++) {
                    if ((headings[i].textContent || '').toLowerCase().includes(needle)) {
                        targetEl = headings[i];
                        break;
                    }
                }
            }
            if (targetEl) {
                targetEl.scrollIntoView({ behavior: 'smooth', block: 'start' });
                targetEl.classList.add('bg-blue-900/40', 'p-1', 'rounded', 'transition-colors');
                setTimeout(() => {
                    targetEl.classList.remove('bg-blue-900/40', 'p-1', 'rounded', 'transition-colors');
                }, 2000);
            }
        }

        function filterDbDocs(query) {
            filterDocsSections(query, 'db-docs');
        }

        function filterDocsSections(query, prefix) {
            const clearBtn = document.getElementById(prefix + '-clear-filter');
            if (clearBtn) clearBtn.classList.toggle('hidden', !query);
            const container = document.getElementById(prefix + '-body');
            if (!container) return;

            query = (query || '').trim().toLowerCase();
            const sections = container.querySelectorAll('h2');
            if (!query) {
                container.querySelectorAll('*').forEach(el => el.classList.remove('hidden'));
                return;
            }

            sections.forEach(sec => {
                let next = sec.nextElementSibling;
                let hasMatch = sec.textContent.toLowerCase().includes(query);
                const secElements = [sec];
                while (next && next.tagName !== 'H2') {
                    if (next.textContent.toLowerCase().includes(query)) {
                        hasMatch = true;
                    }
                    secElements.push(next);
                    next = next.nextElementSibling;
                }
                secElements.forEach(el => {
                    el.classList.toggle('hidden', !hasMatch);
                });
            });
        }

        function clearDbDocsFilter() {
            const input = document.getElementById('db-docs-filter');
            if (input) {
                input.value = '';
                filterDbDocs('');
            }
        }

        function copySnippetText(btn, codeId) {
            const el = document.getElementById(codeId);
            if (!el) return;
            const text = (el.innerText || el.textContent || '').trim();
            navigator.clipboard.writeText(text).then(() => {
                const orig = btn.innerHTML;
                btn.innerHTML = '<span class="text-emerald-400">✓ Copied!</span>';
                setTimeout(() => { btn.innerHTML = orig; }, 1800);
            }).catch(err => console.error('Copy failed:', err));
        }

        function useSnippetInInput(codeId) {
            const el = document.getElementById(codeId);
            if (!el) return;
            const text = (el.innerText || el.textContent || '').trim();
            const dbModal = document.getElementById('database-modal');
            if (dbModal && !dbModal.classList.contains('hidden')) {
                const connInput = document.getElementById('db-conn-str');
                if (connInput) {
                    connInput.value = text;
                    closeDbDocsModal();
                    return;
                }
            }
            const nodeModal = document.getElementById('node-modal');
            if (nodeModal && !nodeModal.classList.contains('hidden')) {
                // If it's a URL and we're editing http_client, set attr_uri or attr_url
                if (text.startsWith('http://') || text.startsWith('https://')) {
                    const urlInput = document.querySelector('#modal-fields-container input[name="attr_uri"]') ||
                                     document.querySelector('#modal-fields-container input[name="attr_url"]');
                    if (urlInput) {
                        urlInput.value = text;
                        closeHttpDocsModal();
                        return;
                    }
                }
                // If it's an XML snippet for http_client
                if (text.startsWith('<http_client') || text.includes('<http_client')) {
                    const urlMatch = text.match(/\b(?:uri|url)="([^"]+)"/);
                    const methodMatch = text.match(/method="([^"]+)"/);
                    const headersMatch = text.match(/headers="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|output_var|into)="([^"]+)"/);
                    const statusMatch = text.match(/\b(?:status_code_var|status_code_variable|status_var|status_variable|status_into)="([^"]+)"/);
                    const timeoutMatch = text.match(/timeout="([^"]+)"/);

                    if (urlMatch) {
                        const urlInput = document.querySelector('#modal-fields-container input[name="attr_uri"]') ||
                                         document.querySelector('#modal-fields-container input[name="attr_url"]');
                        if (urlInput) urlInput.value = urlMatch[1];
                    }
                    if (methodMatch) {
                        const methodSelect = document.querySelector('#modal-fields-container select[name="attr_method"]');
                        if (methodSelect) methodSelect.value = methodMatch[1];
                    }
                    if (headersMatch) {
                        const headersInput = document.querySelector('#modal-fields-container input[name="attr_headers"]');
                        if (headersInput) headersInput.value = headersMatch[1];
                    }
                    if (intoMatch) {
                        const intoInput = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                          document.querySelector('#modal-fields-container input[name="attr_into"]');
                        if (intoInput) intoInput.value = intoMatch[1];
                    }
                    if (statusMatch) {
                        const statusInput = document.querySelector('#modal-fields-container input[name="attr_status_code_var"]') ||
                                            document.querySelector('#modal-fields-container input[name="attr_status_into"]');
                        if (statusInput) statusInput.value = statusMatch[1];
                    }
                    if (timeoutMatch) {
                        const timeoutInput = document.querySelector('#modal-fields-container input[name="attr_timeout"]');
                        if (timeoutInput) timeoutInput.value = timeoutMatch[1];
                    }
                    const cdataMatch = text.match(/<!\[CDATA\[([\s\S]*?)\]\]>/) || text.match(/>([^<]+)<\/http_client>/);
                    if (cdataMatch) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = cdataMatch[1].trim();
                        }
                    }
                    closeHttpDocsModal();
                    return;
                }
                // If it's an XML snippet for kafka
                if (text.startsWith('<kafka') || text.includes('<kafka')) {
                    const kafkaTagMatch = text.match(/<kafka\b([^>]*)(?:\/>|>([\s\S]*?)<\/kafka>)/i);
                    const attrPart = kafkaTagMatch ? kafkaTagMatch[1] : text;
                    const kafkaAttrs = ['id', 'operation', 'brokers', 'topic', 'group', 'start_offset', 'commit_offsets', 'input_variable', 'output_variable', 'db', 'target_table', 'timeout', 'idle_timeout', 'max_messages', 'max_message_bytes', 'max_batch_bytes', 'tls', 'tls_ca_file', 'tls_cert_file', 'tls_key_file', 'tls_server_name', 'sasl_mechanism', 'sasl_username', 'sasl_password'];
                    kafkaAttrs.forEach(attrName => {
                        const m = attrPart.match(new RegExp('\\b' + attrName + '="([^"]*)"'));
                        if (m) {
                            const el = document.querySelector('#modal-fields-container [name="attr_' + attrName + '"]') ||
                                       document.querySelector('#modal-fields-container [id="db-input-' + attrName + '"]');
                            if (el && (attrName !== 'id' || !el.value)) {
                                el.value = m[1];
                            }
                        }
                    });
                    if (kafkaTagMatch && kafkaTagMatch[2] && kafkaTagMatch[2].trim()) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = kafkaTagMatch[2].trim();
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for assert
                if (text.startsWith('<assert') || text.includes('<assert')) {
                    const varMatch = text.match(/\b(?:input_variable|var)="([^"]+)"/);
                    const equalsMatch = text.match(/\b(?:equals|value)="([^"]+)"/);
                    const opMatch = text.match(/\boperator="([^"]+)"/);
                    const msgMatch = text.match(/\bmessage="([^"]+)"/);
                    const failMatch = text.match(/\bon_failure="([^"]+)"/);
                    const failVarMatch = text.match(/\b(?:output_variable|fail_var)="([^"]+)"/);
                    const failValMatch = text.match(/\bfail_val="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    if (equalsMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_equals"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_value"]');
                        if (el) el.value = equalsMatch[1];
                    }
                    if (opMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_operator"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_operator"]');
                        if (el) el.value = opMatch[1];
                    }
                    if (msgMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_message"]');
                        if (el) el.value = msgMatch[1];
                    }
                    if (failMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_on_failure"]');
                        if (el) el.value = failMatch[1];
                    }
                    if (failVarMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_fail_var"]');
                        if (el) el.value = failVarMatch[1];
                    }
                    if (failValMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_fail_val"]');
                        if (el) el.value = failValMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for file_read
                if (text.startsWith('<file_read') || text.includes('<file_read')) {
                    const pathMatch = text.match(/\b(?:path|file|filename)="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var|var)="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (pathMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_path"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = pathMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for file_save
                if (text.startsWith('<file_save') || text.includes('<file_save')) {
                    const pathMatch = text.match(/\b(?:path|file)="([^"]+)"/);
                    const srcMatch = text.match(/\b(?:input_variable|source|var)="([^"]+)"/);
                    const appendMatch = text.match(/\bappend="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (pathMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_path"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = pathMatch[1];
                    }
                    if (srcMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_source"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = srcMatch[1];
                    }
                    if (appendMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_append"]');
                        if (el) el.value = appendMatch[1];
                    }
                    const bodyMatch = text.match(/>([^<]+)<\/file_save>/);
                    if (bodyMatch) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = bodyMatch[1].trim();
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for excel_read
                if (text.startsWith('<excel_read') || text.includes('<excel_read')) {
                    const fileMatch = text.match(/\b(?:file|path)="([^"]+)"/);
                    const sheetMatch = text.match(/\bsheet="([^"]+)"/);
                    const headerMatch = text.match(/\bheader="([^"]+)"/);
                    const outMatch = text.match(/\b(?:output_variable|output_var|into)="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_path"]');
                        if (el) el.value = fileMatch[1];
                    }
                    if (sheetMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_sheet"]');
                        if (el) el.value = sheetMatch[1];
                    }
                    if (headerMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_header"]');
                        if (el) el.value = headerMatch[1];
                    }
                    if (outMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]');
                        if (el) el.value = outMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for excel_write
                if (text.startsWith('<excel_write') || text.includes('<excel_write')) {
                    const fileMatch = text.match(/\b(?:file|path)="([^"]+)"/);
                    const sheetMatch = text.match(/\bsheet="([^"]+)"/);
                    const dbMatch = text.match(/\bdb="([^"]+)"/);
                    const varMatch = text.match(/\b(?:input_variable|var)="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_path"]');
                        if (el) el.value = fileMatch[1];
                    }
                    if (sheetMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_sheet"]');
                        if (el) el.value = sheetMatch[1];
                    }
                    if (dbMatch) {
                        const dbInput = document.getElementById('db-input-db') || document.querySelector('#modal-fields-container input[name="attr_db"]');
                        if (dbInput) dbInput.value = dbMatch[1];
                        const dbSelect = document.getElementById('db-select-db');
                        if (dbSelect) dbSelect.value = dbMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    const bodyMatch = text.match(/>([^<]+)<\/excel_write>/);
                    if (bodyMatch) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = bodyMatch[1].trim();
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for json_path
                if (text.startsWith('<json_path') || text.includes('<json_path')) {
                    const srcMatch = text.match(/\b(?:input_variable|source|var)="([^"]+)"/);
                    const qMatch = text.match(/\b(?:path|jsonpath|query)="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var)="([^"]+)"/);
                    const modeMatch = text.match(/\bmode="([^"]+)"/);
                    const fileMatch = text.match(/\bfile="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (srcMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_source"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = srcMatch[1];
                    }
                    if (qMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_path"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_jsonpath"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_query"]');
                        if (el) el.value = qMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    if (modeMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_mode"]');
                        if (el) el.value = modeMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = fileMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for yaml_path
                if (text.startsWith('<yaml_path') || text.includes('<yaml_path')) {
                    const srcMatch = text.match(/\b(?:input_variable|source|var)="([^"]+)"/);
                    const qMatch = text.match(/\b(?:path|yamlpath|query)="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var)="([^"]+)"/);
                    const modeMatch = text.match(/\bmode="([^"]+)"/);
                    const fileMatch = text.match(/\bfile="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (srcMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_source"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = srcMatch[1];
                    }
                    if (qMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_path"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_query"]');
                        if (el) el.value = qMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    if (modeMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_mode"]');
                        if (el) el.value = modeMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = fileMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for xml_xpath / xml_path
                if (text.startsWith('<xml_xpath') || text.includes('<xml_xpath') || text.startsWith('<xml_path') || text.includes('<xml_path')) {
                    const srcMatch = text.match(/\b(?:input_variable|source|var)="([^"]+)"/);
                    const qMatch = text.match(/\b(?:xpath|query)="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var)="([^"]+)"/);
                    const modeMatch = text.match(/\bmode="([^"]+)"/);
                    const fileMatch = text.match(/\bfile="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (srcMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_source"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = srcMatch[1];
                    }
                    if (qMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_xpath"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_query"]');
                        if (el) el.value = qMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    if (modeMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_mode"]');
                        if (el) el.value = modeMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = fileMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for script
                if (text.startsWith('<script') || text.includes('<script')) {
                    const langMatch = text.match(/\b(?:language|lang)="([^"]+)"/);
                    const outMatch = text.match(/\b(?:output_variable|output_var|out_var)="([^"]+)"/);
                    const varMatch = text.match(/\b(?:input_variable|var|variable)="([^"]+)"/);
                    const fileMatch = text.match(/\b(?:file_path|file|path)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const bodyMatch = text.match(/<script\b[^>]*>([\s\S]*?)<\/script>/i);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (langMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_language"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_language"]');
                        if (el) el.value = langMatch[1];
                    }
                    if (outMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = outMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file_path"]');
                        if (el) el.value = fileMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    if (bodyMatch && bodyMatch[1].trim()) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = bodyMatch[1].trim();
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for kv
                if (text.startsWith('<kv') || text.includes('<kv')) {
                    const dbMatch = text.match(/\bdb="([^"]+)"/);
                    const opMatch = text.match(/\bop="([^"]+)"/);
                    const bktMatch = text.match(/\bbucket="([^"]+)"/);
                    const keyMatch = text.match(/\bkey="([^"]+)"/);
                    const valMatch = text.match(/\bvalue="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var)="([^"]+)"/);
                    const varMatch = text.match(/\b(?:input_variable|var|variable)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const bodyMatch = text.match(/<kv\b[^>]*>([\s\S]*?)<\/kv>/i);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (dbMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_db"]');
                        if (el) el.value = dbMatch[1];
                    }
                    if (opMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_op"]');
                        if (el) el.value = opMatch[1];
                    }
                    if (bktMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_bucket"]');
                        if (el) el.value = bktMatch[1];
                    }
                    if (keyMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_key"]');
                        if (el) el.value = keyMatch[1];
                    }
                    if (valMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_value"]');
                        if (el) el.value = valMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    if (bodyMatch && bodyMatch[1].trim()) {
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = bodyMatch[1].trim();
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for sql_bulk
                if (text.startsWith('<sql_bulk') || text.includes('<sql_bulk')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const dbMatch = text.match(/\b(?:db|database)="([^"]+)"/);
                    const tgtDbMatch = text.match(/\b(?:target_db|target_database)="([^"]+)"/);
                    const tgtTblMatch = text.match(/\b(?:target_table|table)="([^"]+)"/);
                    const batchMatch = text.match(/\bbatch_size="([^"]+)"/);
                    const tablockMatch = text.match(/\btablock="([^"]+)"/);
                    const chkMatch = text.match(/\bcheck_constraints="([^"]+)"/);
                    const trigMatch = text.match(/\bfire_triggers="([^"]+)"/);
                    const nullsMatch = text.match(/\bkeep_nulls="([^"]+)"/);
                    const timeoutMatch = text.match(/\btimeout="([^"]+)"/);
                    const inMatch = text.match(/\binput_variable="([^"]+)"/);
                    const outMatch = text.match(/\b(?:output_variable|output_var|out_var)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    const bodyMatch = text.match(/<sql_bulk\b[^>]*>([\s\S]*?)<\/sql_bulk>/i);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (dbMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_db"]');
                        if (el) el.value = dbMatch[1];
                    }
                    if (tgtDbMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_target_db"]');
                        if (el) el.value = tgtDbMatch[1];
                    }
                    if (tgtTblMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_target_table"]');
                        if (el) el.value = tgtTblMatch[1];
                    }
                    if (batchMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_batch_size"]');
                        if (el) el.value = batchMatch[1];
                    }
                    if (tablockMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_tablock"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_tablock"]');
                        if (el) el.value = tablockMatch[1];
                    }
                    if (chkMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_check_constraints"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_check_constraints"]');
                        if (el) el.value = chkMatch[1];
                    }
                    if (trigMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_fire_triggers"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_fire_triggers"]');
                        if (el) el.value = trigMatch[1];
                    }
                    if (nullsMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_keep_nulls"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_keep_nulls"]');
                        if (el) el.value = nullsMatch[1];
                    }
                    if (timeoutMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_timeout"]');
                        if (el) el.value = timeoutMatch[1];
                    }
                    if (inMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]');
                        if (el) el.value = inMatch[1];
                    }
                    if (outMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = outMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    if (bodyMatch && bodyMatch[1].trim()) {
                        let body = bodyMatch[1].trim();
                        if (body.startsWith('<![CDATA[') && body.endsWith(']]>')) {
                            body = body.substring(9, body.length - 3).trim();
                        }
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = body;
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for sql
                if (text.startsWith('<sql') || text.includes('<sql')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const dbMatch = text.match(/\b(?:db|database)="([^"]+)"/);
                    const inMatch = text.match(/\binput_variable="([^"]+)"/);
                    const outMatch = text.match(/\b(?:output_variable|output_var|into)="([^"]+)"/);
                    const timeoutMatch = text.match(/\btimeout="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    const bodyMatch = text.match(/<sql\b[^>]*>([\s\S]*?)<\/sql>/i);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (dbMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_db"]');
                        if (el) el.value = dbMatch[1];
                    }
                    if (inMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]');
                        if (el) el.value = inMatch[1];
                    }
                    if (outMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]');
                        if (el) el.value = outMatch[1];
                    }
                    if (timeoutMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_timeout"]');
                        if (el) el.value = timeoutMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    if (bodyMatch && bodyMatch[1].trim()) {
                        let body = bodyMatch[1].trim();
                        if (body.startsWith('<![CDATA[') && body.endsWith(']]>')) {
                            body = body.substring(9, body.length - 3).trim();
                        }
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = body;
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for template_html or html_template
                if (text.startsWith('<template_html') || text.includes('<template_html') || text.startsWith('<html_template') || text.includes('<html_template')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var|var)="([^"]+)"/);
                    const fileMatch = text.match(/\b(?:file|path)="([^"]+)"/);
                    const nameMatch = text.match(/\bname="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    const bodyMatch = text.match(/<(?:template_html|html_template)\b[^>]*>([\s\S]*?)<\/(?:template_html|html_template)>/i);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = fileMatch[1];
                    }
                    if (nameMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_name"]');
                        if (el) el.value = nameMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    if (bodyMatch && bodyMatch[1].trim()) {
                        let body = bodyMatch[1].trim();
                        if (body.startsWith('<![CDATA[') && body.endsWith(']]>')) {
                            body = body.substring(9, body.length - 3).trim();
                        }
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = body;
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for template
                if (text.startsWith('<template') || text.includes('<template')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const intoMatch = text.match(/\b(?:output_variable|into|output_var|var)="([^"]+)"/);
                    const fileMatch = text.match(/\b(?:file|path)="([^"]+)"/);
                    const nameMatch = text.match(/\bname="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    const bodyMatch = text.match(/<template\b[^>]*>([\s\S]*?)<\/template>/i);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (intoMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_output_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_into"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_output_var"]');
                        if (el) el.value = intoMatch[1];
                    }
                    if (fileMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_file"]');
                        if (el) el.value = fileMatch[1];
                    }
                    if (nameMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_name"]');
                        if (el) el.value = nameMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    if (bodyMatch && bodyMatch[1].trim()) {
                        let body = bodyMatch[1].trim();
                        if (body.startsWith('<![CDATA[') && body.endsWith(']]>')) {
                            body = body.substring(9, body.length - 3).trim();
                        }
                        const contentBox = document.getElementById('modal-content-container');
                        const contentText = document.getElementById('modal-content-text');
                        if (contentBox && contentText) {
                            contentBox.classList.remove('hidden');
                            contentText.value = body;
                        }
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for variable
                if (text.startsWith('<variable') || text.includes('<variable')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const nameMatch = text.match(/\bname="([^"]+)"/);
                    const valMatch = text.match(/\bvalue="([^"]+)"/);
                    const typeMatch = text.match(/\btype="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (nameMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_name"]');
                        if (el) el.value = nameMatch[1];
                    }
                    if (valMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_value"]');
                        if (el) el.value = valMatch[1];
                    }
                    if (typeMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_type"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_type"]');
                        if (el) el.value = typeMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for group
                if (text.startsWith('<group') || text.includes('<group')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const txMatch = text.match(/\b(?:transaction|tx)="([^"]+)"/);
                    const dbMatch = text.match(/\b(?:db|database)="([^"]+)"/);
                    const timeoutMatch = text.match(/\btimeout="([^"]+)"/);
                    const condMatch = text.match(/\b(?:condition|cond)="([^"]+)"/);
                    const ifVarMatch = text.match(/\b(?:input_variable|if_var|var)="([^"]+)"/);
                    const ifEqMatch = text.match(/\b(?:equals|if_equals|if_val|val|value)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (txMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_transaction"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_transaction"]');
                        if (el) el.value = txMatch[1];
                    }
                    if (dbMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_db"]');
                        if (el) el.value = dbMatch[1];
                    }
                    if (timeoutMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_timeout"]');
                        if (el) el.value = timeoutMatch[1];
                    }
                    if (condMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_condition"]');
                        if (el) el.value = condMatch[1];
                    }
                    if (ifVarMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_if_var"]');
                        if (el) el.value = ifVarMatch[1];
                    }
                    if (ifEqMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_equals"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_if_equals"]');
                        if (el) el.value = ifEqMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for preflight
                if (text.startsWith('<preflight') || text.includes('<preflight')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);
                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }
                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for foreach or loop
                if (text.startsWith('<foreach') || text.includes('<foreach') || text.startsWith('<loop') || text.includes('<loop')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const dbMatch = text.match(/\b(?:db|database)="([^"]+)"/);
                    const streamMatch = text.match(/\bstream="([^"]+)"/);
                    const bufferMatch = text.match(/\bbuffer="([^"]+)"/);
                    const modeMatch = text.match(/\bmode="([^"]+)"/);
                    const varMatch = text.match(/\b(?:input_variable|var|variable)="([^"]+)"/);
                    const langMatch = text.match(/\b(?:language|lang)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (dbMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_db"]');
                        if (el) el.value = dbMatch[1];
                    }
                    if (streamMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_stream"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_stream"]');
                        if (el) el.value = streamMatch[1];
                    }
                    if (bufferMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_buffer"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_buffer"]');
                        if (el) el.value = bufferMatch[1];
                    }
                    if (modeMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_mode"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_mode"]');
                        if (el) el.value = modeMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    if (langMatch) {
                        const el = document.querySelector('#modal-fields-container select[name="attr_language"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_language"]');
                        if (el) el.value = langMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }

                    // Extract inline SQL driver query if present before nested tags
                    const bodyMatch = text.match(/<(?:\w+:)?(?:foreach|loop)[^>]*>([\s\S]*?)<\/(?:\w+:)?(?:foreach|loop)>/i);
                    if (bodyMatch && bodyMatch[1]) {
                        let queryContent = bodyMatch[1].trim();
                        // Strip out CDATA wrapper if present
                        const cdataMatch = queryContent.match(/<!\[CDATA\[([\s\S]*?)\]\]>/i);
                        if (cdataMatch) queryContent = cdataMatch[1].trim();
                        // Cut off at first child tag if any
                        const childTagIdx = queryContent.search(/<[a-zA-Z]/);
                        if (childTagIdx !== -1) {
                            queryContent = queryContent.substring(0, childTagIdx).trim();
                        }
                        if (queryContent) {
                            const contentEl = document.getElementById('modal-content');
                            if (contentEl) contentEl.value = queryContent;
                        }
                    }

                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for while
                if (text.startsWith('<while') || text.includes('<while')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const condMatch = text.match(/\b(?:condition|cond)="([^"]+)"/);
                    const varMatch = text.match(/\b(?:input_variable|var|if_var)="([^"]+)"/);
                    const eqMatch = text.match(/\b(?:equals|val|value|if_val|if_equals)="([^"]+)"/);
                    const maxIterMatch = text.match(/\b(?:max_iterations|max_loops)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (condMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_condition"]');
                        if (el) el.value = condMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    if (eqMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_equals"]');
                        if (el) el.value = eqMatch[1];
                    }
                    if (maxIterMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_max_iterations"]');
                        if (el) el.value = maxIterMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }

                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for parallel
                if (text.startsWith('<parallel') || text.includes('<parallel')) {
                    const maxThreadsMatch = text.match(/\b(?:max_threads|threads|concurrency|max_concurrency)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);

                    if (maxThreadsMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_max_threads"]');
                        if (el) el.value = maxThreadsMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }

                    closeDocModal();
                    return;
                }
                // If it's an XML snippet for if
                if (text.startsWith('<if') || text.includes('<if')) {
                    const idMatch = text.match(/\bid="([^"]+)"/);
                    const condMatch = text.match(/\b(?:condition|cond)="([^"]+)"/);
                    const varMatch = text.match(/\b(?:input_variable|var|if_var)="([^"]+)"/);
                    const eqMatch = text.match(/\b(?:equals|val|value|if_val|if_equals)="([^"]+)"/);
                    const descMatch = text.match(/\bdescription="([^"]+)"/);

                    if (idMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_id"]');
                        if (el && !el.value) el.value = idMatch[1];
                    }
                    if (condMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_condition"]');
                        if (el) el.value = condMatch[1];
                    }
                    if (varMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_input_variable"]') ||
                                   document.querySelector('#modal-fields-container input[name="attr_var"]');
                        if (el) el.value = varMatch[1];
                    }
                    if (eqMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_equals"]');
                        if (el) el.value = eqMatch[1];
                    }
                    if (descMatch) {
                        const el = document.querySelector('#modal-fields-container input[name="attr_description"]');
                        if (el) el.value = descMatch[1];
                    }

                    closeDocModal();
                    return;
                }
                const nodeConnInput = document.querySelector('#modal-fields-container input[name="attr_connection_string"]') ||
                                      document.getElementById('attr_connection_string');
                if (nodeConnInput) {
                    nodeConnInput.value = text;
                    closeDbDocsModal();
                    return;
                }
            }
            navigator.clipboard.writeText(text);
        }

        function copyDbDocsRaw() {
            if (!dbDocsRawContent) return;
            navigator.clipboard.writeText(dbDocsRawContent).then(() => {
                const btn = document.getElementById('btn-copy-raw-docs');
                if (btn) {
                    const orig = btn.textContent;
                    btn.textContent = '✓ Copied Markdown!';
                    setTimeout(() => { btn.textContent = orig; }, 1800);
                }
            });
        }

        // ==========================================
        // HTTP CLIENT DOCS MODAL
        // ==========================================
        let httpDocsRawContent = '';
        let httpDocsLoaded = false;

        function openHttpDocsModal(preferredSection) {
            const modal = document.getElementById('http-docs-modal');
            if (!modal) return;
            modal.classList.remove('hidden');

            if (!httpDocsLoaded) {
                document.getElementById('http-docs-loading').classList.remove('hidden');
                document.getElementById('http-docs-body').classList.add('hidden');
                fetch('/api/docs/http-client')
                    .then(res => {
                        if (!res.ok) throw new Error('HTTP ' + res.status);
                        return res.json();
                    })
                    .then(data => {
                        httpDocsRawContent = data.content || '';
                        const html = renderMarkdownToHtml(httpDocsRawContent);
                        const body = document.getElementById('http-docs-body');
                        body.innerHTML = html;
                        document.getElementById('http-docs-loading').classList.add('hidden');
                        body.classList.remove('hidden');
                        httpDocsLoaded = true;
                        if (preferredSection) {
                            setTimeout(() => jumpToHttpSection(preferredSection), 150);
                        }
                    })
                    .catch(err => {
                        document.getElementById('http-docs-loading').innerHTML =
                            '<div class="text-rose-400 p-4 border border-rose-900/50 rounded bg-rose-950/20">Failed to load documentation: ' + escapeHtml(err.message) + '</div>';
                    });
            } else {
                if (preferredSection) {
                    setTimeout(() => jumpToHttpSection(preferredSection), 50);
                }
            }
        }

        function closeHttpDocsModal() {
            const modal = document.getElementById('http-docs-modal');
            if (modal) modal.classList.add('hidden');
        }

        function jumpToHttpSection(sec) {
            if (!sec) return;
            sec = sec.toLowerCase();
            const map = {
                'attributes': 'sec-2-complete-attribute-specification',
                'core': 'sec-2-1-core-request-variable-attributes',
                'headers': 'sec-2-1-core-request-variable-attributes',
                'client': 'sec-2-2-go-http-client-settings',
                'timeout': 'sec-2-2-go-http-client-settings',
                'tls': 'sec-2-3-go-http-transport-tls-tuning',
                'proxy': 'sec-2-3-go-http-transport-tls-tuning',
                'payload': 'sec-3-payload-resolution-variable-interpolation',
                'payloads': 'sec-3-payload-resolution-variable-interpolation',
                'vars': 'sec-3-payload-resolution-variable-interpolation',
                'loops': 'sec-4-control-flow-loop-integration',
                'parallel': 'sec-4-3-concurrent-requests-parallel',
                'examples': 'sec-5-comprehensive-pipeline-examples'
            };
            const targetId = map[sec] || ('sec-' + sec);
            const targetEl = document.getElementById(targetId);
            if (targetEl) {
                targetEl.scrollIntoView({ behavior: 'smooth', block: 'start' });
                targetEl.classList.add('bg-blue-900/40', 'p-1', 'rounded', 'transition-colors');
                setTimeout(() => {
                    targetEl.classList.remove('bg-blue-900/40', 'p-1', 'rounded', 'transition-colors');
                }, 2000);
            }
        }

        function filterHttpDocs(query) {
            filterDocsSections(query, 'http-docs');
        }

        function clearHttpDocsFilter() {
            const input = document.getElementById('http-docs-filter');
            if (input) {
                input.value = '';
                filterHttpDocs('');
            }
        }

        function copyHttpDocsRaw() {
            if (!httpDocsRawContent) return;
            navigator.clipboard.writeText(httpDocsRawContent).then(() => {
                const btn = document.getElementById('btn-copy-raw-http-docs');
                if (btn) {
                    const orig = btn.textContent;
                    btn.textContent = '✓ Copied Markdown!';
                    setTimeout(() => { btn.textContent = orig; }, 1800);
                }
            });
        }

        // ==========================================
        // COMPONENT DOCS MODAL (assert, file_read, file_save, excel_read, excel_write, json_path, yaml_path, xml_xpath)
        // ==========================================
        let currentComponentDocTopic = '';
        const componentDocsRawContent = {};
        const COMPONENT_DOCS_CONFIG = {
            'assert': {
                title: 'Assertion & Quality Gates Guide',
                filename: 'docs/assert.md',
                icon: '⚖️',
                desc: 'Quality gates, expressions (gt, eq, lt), conditions, failure actions (halt/warn), and failure variables',
                endpoint: '/api/docs/assert'
            },
            'file_read': {
                title: 'File Read Node Guide',
                filename: 'docs/file_read.md',
                icon: '📂',
                desc: 'Reading disk files into pipeline variables with path interpolation and payload handling',
                endpoint: '/api/docs/file-read'
            },
            'file_save': {
                title: 'File Save Node Guide',
                filename: 'docs/file_save.md',
                icon: '💾',
                desc: 'Writing variables, templates, or inline text to local filesystem (overwrite/append modes)',
                endpoint: '/api/docs/file-save'
            },
            'excel_read': {
                title: 'Excel Read (.xlsx) Guide',
                filename: 'docs/excel_read.md',
                icon: '📊',
                desc: 'Extracting spreadsheet rows into JSON arrays with worksheet selection and header parsing',
                endpoint: '/api/docs/excel-read'
            },
            'excel_write': {
                title: 'Excel Write (.xlsx) Guide',
                filename: 'docs/excel_write.md',
                icon: '📈',
                desc: 'Exporting SQL database query results directly into styled native Excel workbooks',
                endpoint: '/api/docs/excel-write'
            },
            'json_path': {
                title: 'JSONPath Extraction Guide',
                filename: 'docs/json_path.md',
                icon: '🔍',
                desc: 'Querying and extracting JSON elements using JSONPath expressions and formatting modes',
                endpoint: '/api/docs/json-path'
            },
            'yaml_path': {
                title: 'YAMLPath Extraction Guide',
                filename: 'docs/yaml_path.md',
                icon: '📝',
                desc: 'Evaluating path queries against YAML files and manifests with JSON/YAML output conversion',
                endpoint: '/api/docs/yaml-path'
            },
            'xml_xpath': {
                title: 'XML XPath Extraction Guide',
                filename: 'docs/xml_path.md',
                icon: '🏷️',
                desc: 'Evaluating XPath expressions on XML strings or disk files into text, tags, or arrays',
                endpoint: '/api/docs/xml-path'
            },
            'xml_path': {
                title: 'XML XPath Extraction Guide',
                filename: 'docs/xml_path.md',
                icon: '🏷️',
                desc: 'Evaluating XPath expressions on XML strings or disk files into text, tags, or arrays',
                endpoint: '/api/docs/xml-path'
            },
            'script': {
                title: 'Script Node & Runtimes Guide',
                filename: 'docs/script.md',
                icon: '📜',
                desc: 'Cross-platform dynamic script execution with embedded Go interpreter, PowerShell, Bash, POSIX sh, and CSX',
                endpoint: '/api/docs/script'
            },
            'kv': {
                title: 'Key-Value (KV) Operations Guide',
                filename: 'docs/kv.md',
                icon: '🗄️',
                desc: 'Atomic operations (get, put, delete, scan) on embedded (bbolt, BadgerDB) and distributed stores (Redis, etcd)',
                endpoint: '/api/docs/kv'
            },
            'kv_bulk': {
                title: 'Key-Value Bulk Streaming Guide',
                filename: 'docs/kv.md',
                icon: '🗄️',
                desc: 'High-throughput data streaming between relational SQL databases and Key-Value stores',
                endpoint: '/api/docs/kv'
            },
            'sql': {
                title: 'SQL Query & Command Guide',
                filename: 'docs/sql.md',
                icon: '⚡',
                desc: 'Native SQL execution, intelligent query vs DML detection, scalar summaries, and atomic transaction groups',
                endpoint: '/api/docs/sql'
            },
            'sql_bulk': {
                title: 'SQL Bulk Streaming Replication Guide',
                filename: 'docs/sql_bulk.md',
                icon: '🚀',
                desc: 'High-performance bulk stream copies with constant memory, batch sizing, and SQL Server minimal logging',
                endpoint: '/api/docs/sql-bulk'
            },
            'template': {
                title: 'Text Template Generator Guide',
                filename: 'docs/template.md',
                icon: '📄',
                desc: 'Go text/template rendering for configurations, dynamic SQL queries, and webhook payloads',
                endpoint: '/api/docs/template'
            },
            'template_html': {
                title: 'HTML Template Generator Guide',
                filename: 'docs/template_html.md',
                icon: '🌐',
                desc: 'Context-aware HTML templating with automatic escaping to prevent XSS in reports and emails',
                endpoint: '/api/docs/template-html'
            },
            'html_template': {
                title: 'HTML Template Generator Guide',
                filename: 'docs/template_html.md',
                icon: '🌐',
                desc: 'Context-aware HTML templating with automatic escaping to prevent XSS in reports and emails',
                endpoint: '/api/docs/template-html'
            },
            'variable': {
                title: 'Pipeline Variables Guide',
                filename: 'docs/variable.md',
                icon: '📦',
                desc: 'Dynamic environment variables, type conversion, thread isolation, and interpolation across pipeline steps',
                endpoint: '/api/docs/variable'
            },
            'variables': {
                title: 'Pipeline Variables Guide',
                filename: 'docs/variable.md',
                icon: '📦',
                desc: 'Dynamic environment variables, type conversion, thread isolation, and interpolation across pipeline steps',
                endpoint: '/api/docs/variable'
            },
            'group': {
                title: 'Execution Group & Transactions Guide',
                filename: 'docs/group.md',
                icon: '📦',
                desc: 'Sequential step grouping, atomic database transactions, dialect-aware savepoints, timeouts, and error retry policies',
                endpoint: '/api/docs/group'
            },
            'preflight': {
                title: 'Preflight Setup & Validation Guide',
                filename: 'docs/preflight.md',
                icon: '🛫',
                desc: 'Pre-execution quality gates, environment readiness checks, assertions, and split file orchestration',
                endpoint: '/api/docs/preflight'
            },
            'foreach': {
                title: 'Foreach Loop & Driver Query Guide',
                filename: 'docs/foreach.md',
                icon: '🔁',
                desc: 'Relational query cursor streaming, in-memory buffering, automatic column variable mapping, and per-iteration transactions',
                endpoint: '/api/docs/foreach'
            },
            'loop': {
                title: 'Foreach Loop & Driver Query Guide',
                filename: 'docs/foreach.md',
                icon: '🔁',
                desc: 'Relational query cursor streaming, in-memory buffering, automatic column variable mapping, and per-iteration transactions',
                endpoint: '/api/docs/foreach'
            },
            'while': {
                title: 'While Loop & Polling Guide',
                filename: 'docs/while.md',
                icon: '🔄',
                desc: 'Conditional repetition, external status polling, WHILE_INDEX iteration tracking, and max_iterations safety guards',
                endpoint: '/api/docs/while'
            },
            'parallel': {
                title: 'Parallel Execution & Concurrency Guide',
                filename: 'docs/parallel.md',
                icon: '⚡',
                desc: 'Concurrent branch execution across worker goroutines, thread pool limits, synchronized join barrier, and connection pool sizing',
                endpoint: '/api/docs/parallel'
            },
            'if': {
                title: 'Conditional Branching Guide (If / Then / Else)',
                filename: 'docs/if_then_else.md',
                icon: '🔀',
                desc: 'Conditional routing, dynamic predicates, then/else branch execution, and inline step condition gates',
                endpoint: '/api/docs/if'
            },
            'if_then_else': {
                title: 'Conditional Branching Guide (If / Then / Else)',
                filename: 'docs/if_then_else.md',
                icon: '🔀',
                desc: 'Conditional routing, dynamic predicates, then/else branch execution, and inline step condition gates',
                endpoint: '/api/docs/if'
            },
            'if-then-else': {
                title: 'Conditional Branching Guide (If / Then / Else)',
                filename: 'docs/if_then_else.md',
                icon: '🔀',
                desc: 'Conditional routing, dynamic predicates, then/else branch execution, and inline step condition gates',
                endpoint: '/api/docs/if'
            },
            'kafka': {
                title: 'Kafka Read / Write Guide',
                filename: 'docs/kafka.md',
                icon: '📨',
                desc: 'Bounded Kafka reads and writes, commit_offsets, idle_timeout, variable payloads, SQL integration, TLS, and SASL',
                endpoint: '/api/docs/kafka'
            },
            'lock': {
                title: 'Distributed Lock Container Guide (<lock>)',
                filename: 'docs/lock.md',
                icon: '🔒',
                desc: 'Distributed mutual-exclusion locks across Redis, etcd, Postgres, MSSQL, MySQL, SQLite, and Oracle with TTL and timeouts',
                endpoint: '/api/docs/lock'
            },
            'hdfs': {
                title: 'Hadoop & HDFS Ecosystem Guide (<hdfs>)',
                filename: 'docs/hadoop.md',
                icon: '🐘',
                desc: 'Pure-Go HDFS RPC, WebHDFS/Knox, Hive/Impala/SparkSQL, Trino, and HDFS-staged bulk loading',
                endpoint: '/api/docs/hdfs'
            },
            'hadoop_job': {
                title: 'Hadoop & Apache Livy Job Guide (<hadoop_job> / <livy>)',
                filename: 'docs/hadoop_job.md',
                icon: '🚀',
                desc: 'Submitting, polling, and canceling Apache Livy Spark batches and YARN jobs with SPNEGO/Kerberos auth',
                endpoint: '/api/docs/hadoop-job'
            },
            'livy': {
                title: 'Apache Livy Spark Batch Guide (<livy>)',
                filename: 'docs/hadoop_job.md',
                icon: '🚀',
                desc: 'Submitting Scala/Java JAR and PySpark batch jobs to Apache Livy with structured attributes or inline JSON',
                endpoint: '/api/docs/livy'
            },
            'yarn_job': {
                title: 'YARN ResourceManager Job Guide (<yarn_job>)',
                filename: 'docs/yarn_job.md',
                icon: '🧶',
                desc: 'Direct YARN ResourceManager REST API application submission, polling, diagnostics, and automatic kill on cancel',
                endpoint: '/api/docs/yarn-job'
            }
        };

        function openDocModal(topic, preferredSection) {
            const modal = document.getElementById('component-docs-modal');
            if (!modal) return;
            const normTopic = (topic || 'assert').toLowerCase();
            const config = COMPONENT_DOCS_CONFIG[normTopic] || COMPONENT_DOCS_CONFIG['assert'];
            currentComponentDocTopic = normTopic;

            const iconEl = document.getElementById('component-docs-icon');
            const titleEl = document.getElementById('component-docs-title');
            const badgeEl = document.getElementById('component-docs-file-badge');
            const descEl = document.getElementById('component-docs-desc');
            if (iconEl) iconEl.textContent = config.icon;
            if (titleEl) titleEl.textContent = config.title;
            if (badgeEl) badgeEl.textContent = config.filename;
            if (descEl) descEl.textContent = config.desc;

            modal.classList.remove('hidden');

            const loadingEl = document.getElementById('component-docs-loading');
            const bodyEl = document.getElementById('component-docs-body');

            if (componentDocsRawContent[normTopic]) {
                bodyEl.innerHTML = renderMarkdownToHtml(componentDocsRawContent[normTopic]);
                loadingEl.classList.add('hidden');
                bodyEl.classList.remove('hidden');
                updateDocModalNav(normTopic);
                if (preferredSection) {
                    setTimeout(() => jumpToDocSection(preferredSection), 50);
                }
            } else {
                loadingEl.classList.remove('hidden');
                bodyEl.classList.add('hidden');
                fetch(config.endpoint)
                    .then(res => {
                        if (!res.ok) throw new Error('HTTP ' + res.status);
                        return res.json();
                    })
                    .then(data => {
                        const content = data.content || '';
                        componentDocsRawContent[normTopic] = content;
                        bodyEl.innerHTML = renderMarkdownToHtml(content);
                        loadingEl.classList.add('hidden');
                        bodyEl.classList.remove('hidden');
                        updateDocModalNav(normTopic);
                        if (preferredSection) {
                            setTimeout(() => jumpToDocSection(preferredSection), 150);
                        }
                    })
                    .catch(err => {
                        loadingEl.innerHTML =
                            '<div class="text-rose-400 p-4 border border-rose-900/50 rounded bg-rose-950/20">Failed to load documentation: ' + escapeHtml(err.message) + '</div>';
                    });
            }
        }

        function closeDocModal() {
            const modal = document.getElementById('component-docs-modal');
            if (modal) modal.classList.add('hidden');
        }

        function updateDocModalNav(topic) {
            const nav = document.getElementById('component-docs-nav-bar');
            if (!nav) return;
            const bodyEl = document.getElementById('component-docs-body');
            if (!bodyEl) return;
            const h2s = bodyEl.querySelectorAll('h2');
            let btnsHtml = '<span class="text-slate-500 mr-1">Jump:</span>';
            const colors = ['hover:bg-blue-600', 'hover:bg-cyan-600', 'hover:bg-emerald-600', 'hover:bg-amber-600', 'hover:bg-purple-600', 'hover:bg-rose-600'];
            let count = 0;
            h2s.forEach(h => {
                if (count >= 6) return;
                const id = h.id;
                const title = (h.textContent || '').replace(/^\d+(\.\d+)*\s*/, '').trim();
                const shortTitle = title.length > 20 ? title.substring(0, 18) + '...' : title;
                const colorClass = colors[count % colors.length];
                btnsHtml += '<button type="button" onclick="document.getElementById(\'' + id + '\').scrollIntoView({behavior:\'smooth\',block:\'start\'})" class="px-2 py-0.5 rounded bg-slate-800 ' + colorClass + ' text-slate-300 hover:text-white transition cursor-pointer" title="' + escapeHtml(title) + '">' + escapeHtml(shortTitle) + '</button>';
                count++;
            });
            nav.innerHTML = btnsHtml;
        }

        function jumpToDocSection(sec) {
            if (!sec) return;
            const container = document.getElementById('component-docs-body');
            if (!container) return;
            sec = sec.toLowerCase();
            const headings = container.querySelectorAll('h1, h2, h3');
            for (let i = 0; i < headings.length; i++) {
                const text = headings[i].textContent.toLowerCase();
                if (text.includes(sec)) {
                    headings[i].scrollIntoView({ behavior: 'smooth', block: 'start' });
                    headings[i].classList.add('bg-blue-900/40', 'p-1', 'rounded', 'transition-colors');
                    setTimeout(() => {
                        headings[i].classList.remove('bg-blue-900/40', 'p-1', 'rounded', 'transition-colors');
                    }, 2000);
                    return;
                }
            }
        }

        function filterComponentDocs(query) {
            filterDocsSections(query, 'component-docs');
        }

        function clearComponentDocsFilter() {
            const input = document.getElementById('component-docs-filter');
            if (input) {
                input.value = '';
                filterComponentDocs('');
            }
        }

        function copyComponentDocsRaw() {
            const raw = componentDocsRawContent[currentComponentDocTopic];
            if (!raw) return;
            navigator.clipboard.writeText(raw).then(() => {
                const btn = document.getElementById('btn-copy-raw-component-docs');
                if (btn) {
                    const orig = btn.textContent;
                    btn.textContent = '✓ Copied Markdown!';
                    setTimeout(() => { btn.textContent = orig; }, 1800);
                }
            });
        }

        function renderMarkdownToHtml(md) {
            if (!md) return '';
            const lines = md.split(/\r?\n/);
            let html = '';
            let inCode = false;
            let codeLang = '';
            let codeBuffer = [];
            let inTable = false;
            let tableHeader = true;
            let inList = false;

            const fence = String.fromCharCode(96, 96, 96);
            const inlineCodeRegex = new RegExp('\\x60([^\\x60]+)\\x60', 'g');

            function formatInline(text) {
                text = text.replace(/\*\*(.*?)\*\*/g, '<strong class="text-white font-semibold">$1</strong>');
                text = text.replace(inlineCodeRegex, '<code class="bg-slate-800 text-cyan-300 px-1.5 py-0.5 rounded text-[11px] font-mono border border-slate-700/60">$1</code>');
                text = text.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer" class="text-cyan-400 hover:text-cyan-300 underline underline-offset-2">$1</a>');
                text = text.replace(/&lt;br\s*\/?&gt;/gi, '<br>');
                return text;
            }

            for (let i = 0; i < lines.length; i++) {
                const line = lines[i];

                if (line.trim().startsWith(fence)) {
                    if (inCode) {
                        const rawCode = codeBuffer.join('\n');
                        const escapedCode = escapeHtml(rawCode);
                        const codeId = 'code-snippet-' + Math.random().toString(36).substring(2, 9);
                        const isSingleLine = !rawCode.includes('\n') && (rawCode.includes('://') || rawCode.includes('server=') || rawCode.includes('host=') || rawCode.includes('user='));
                        const isHttpClientExample = rawCode.trim().startsWith('<http_client') || rawCode.trim().includes('<http_client');
                        const isXmlExample = /<(?:assert|file_read|file_save|excel_read|excel_write|json_path|yaml_path|xml_xpath|xml_path|script|kv|kv_bulk|sql|sql_bulk|template|template_html|html_template|variable|variables|group|preflight|foreach|loop|while|parallel|if|kafka|lock|hdfs|hadoop_job|livy|yarn_job)\b/i.test(rawCode);
                        let insertBtn = '';
                        if (isSingleLine || isHttpClientExample || isXmlExample) {
                            insertBtn = '<button type="button" onclick="useSnippetInInput(\'' + codeId + '\')" class="hover:text-amber-300 text-[11px] flex items-center space-x-1 px-1.5 py-0.5 rounded bg-slate-800/80 hover:bg-slate-700 border border-slate-700/60 transition cursor-pointer" title="Insert snippet into form"><span>⚡ Use Example</span></button>';
                        }
                        html += '<div class="relative group my-2.5 rounded-lg overflow-hidden border border-slate-800 bg-slate-950">';
                        html += '  <div class="flex items-center justify-between px-3 py-1.5 bg-slate-900/90 border-b border-slate-800 text-[11px] font-mono text-slate-400 select-none">';
                        html += '    <span class="text-cyan-400 font-semibold">' + (codeLang || 'text') + '</span>';
                        html += '    <div class="flex items-center space-x-2">';
                        html += insertBtn;
                        html += '      <button type="button" onclick="copySnippetText(this, \'' + codeId + '\')" class="hover:text-cyan-300 text-[11px] flex items-center space-x-1 px-1.5 py-0.5 rounded bg-slate-800/80 hover:bg-slate-700 border border-slate-700/60 transition cursor-pointer"><span>📋 Copy</span></button>';
                        html += '    </div>';
                        html += '  </div>';
                        html += '  <pre class="p-3 text-cyan-300 font-mono text-[11px] overflow-x-auto whitespace-pre leading-relaxed custom-scrollbar"><code id="' + codeId + '">' + escapedCode + '</code></pre>';
                        html += '</div>';
                        inCode = false;
                        codeBuffer = [];
                        codeLang = '';
                    } else {
                        if (inTable) { html += '</tbody></table></div>'; inTable = false; }
                        if (inList) { html += '</ul>'; inList = false; }
                        inCode = true;
                        codeLang = line.trim().substring(3).trim();
                        codeBuffer = [];
                    }
                    continue;
                }

                if (inCode) {
                    codeBuffer.push(line);
                    continue;
                }

                if (line.trim().startsWith('|') && line.trim().endsWith('|')) {
                    if (inList) { html += '</ul>'; inList = false; }
                    const isSep = /^\|[\s-:]+(\|[\s-:]+)+\|$/.test(line.trim());
                    if (isSep) {
                        tableHeader = false;
                        continue;
                    }
                    const cells = line.trim().split('|').slice(1, -1);
                    if (!inTable) {
                        html += '<div class="overflow-x-auto my-3 rounded-lg border border-slate-800 custom-scrollbar">';
                        html += '<table class="w-full text-left text-xs divide-y divide-slate-800">';
                        html += '<thead class="bg-slate-900/90 text-[11px] font-semibold text-slate-300 uppercase tracking-wider"><tr>';
                        cells.forEach(c => {
                            html += '<th class="p-2.5 font-bold">' + formatInline(escapeHtml(c.trim())) + '</th>';
                        });
                        html += '</tr></thead><tbody class="divide-y divide-slate-800/60 bg-slate-950/40">';
                        inTable = true;
                        tableHeader = false;
                        continue;
                    } else {
                        html += '<tr class="hover:bg-slate-900/40 transition-colors">';
                        cells.forEach(c => {
                            html += '<td class="p-2.5 text-slate-300 align-top">' + formatInline(escapeHtml(c.trim())) + '</td>';
                        });
                        html += '</tr>';
                        continue;
                    }
                } else if (inTable) {
                    html += '</tbody></table></div>';
                    inTable = false;
                }

                if (/^[\*\-]\s+(.*)$/.test(line.trim())) {
                    const itemText = line.trim().replace(/^[\*\-]\s+/, '');
                    if (!inList) {
                        html += '<ul class="space-y-1 my-2">';
                        inList = true;
                    }
                    html += '<li class="ml-4 list-disc text-slate-300">' + formatInline(escapeHtml(itemText)) + '</li>';
                    continue;
                } else if (inList && line.trim() === '') {
                    html += '</ul>';
                    inList = false;
                }

                if (line.trim().startsWith('>')) {
                    const content = line.trim().substring(1).trim();
                    if (content.startsWith('[!NOTE]')) {
                        html += '<div class="p-3 my-2.5 bg-blue-950/40 border border-blue-800/60 rounded-lg text-blue-200 text-xs flex items-start space-x-2"><span class="text-base leading-none">ℹ️</span><div><strong class="font-semibold block text-blue-300 mb-1">NOTE</strong>';
                    } else if (content.startsWith('[!TIP]')) {
                        html += '<div class="p-3 my-2.5 bg-emerald-950/40 border border-emerald-800/60 rounded-lg text-emerald-200 text-xs flex items-start space-x-2"><span class="text-base leading-none">💡</span><div><strong class="font-semibold block text-emerald-300 mb-1">TIP</strong>';
                    } else if (content.startsWith('[!WARNING]')) {
                        html += '<div class="p-3 my-2.5 bg-amber-950/40 border border-amber-800/60 rounded-lg text-amber-200 text-xs flex items-start space-x-2"><span class="text-base leading-none">⚠️</span><div><strong class="font-semibold block text-amber-300 mb-1">WARNING</strong>';
                    } else {
                        html += '<p class="text-xs text-slate-300">' + formatInline(escapeHtml(content)) + '</p>';
                    }
                    if (i === lines.length - 1 || !lines[i+1].trim().startsWith('>')) {
                        html += '</div></div>';
                    }
                    continue;
                }

                if (line.startsWith('# ')) {
                    html += '<h1 class="text-xl font-bold text-white mt-4 mb-2 pb-2 border-b border-slate-800">' + formatInline(escapeHtml(line.substring(2))) + '</h1>';
                    continue;
                }
                if (line.startsWith('## ')) {
                    const h2Text = line.substring(3).trim();
                    const slug = 'sec-' + h2Text.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '');
                    html += '<h2 id="' + slug + '" class="text-base font-bold text-white mt-6 mb-2 pb-1.5 border-b border-slate-800 flex items-center space-x-2"><span class="text-cyan-400">#</span><span>' + formatInline(escapeHtml(h2Text)) + '</span></h2>';
                    continue;
                }
                if (line.startsWith('### ')) {
                    const h3Text = line.substring(4).trim();
                    const slug = 'sec-' + h3Text.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '');
                    html += '<h3 id="' + slug + '" class="text-sm font-semibold text-cyan-300 mt-4 mb-1.5">' + formatInline(escapeHtml(h3Text)) + '</h3>';
                    continue;
                }
                if (line.startsWith('#### ')) {
                    html += '<h4 class="text-xs font-semibold text-amber-300 mt-3 mb-1 flex items-center space-x-1.5"><span>🔹</span><span>' + formatInline(escapeHtml(line.substring(5))) + '</span></h4>';
                    continue;
                }

                if (/^---$/.test(line.trim())) {
                    html += '<hr class="border-slate-800 my-4">';
                    continue;
                }

                if (line.trim() === '') continue;

                html += '<p class="my-1.5 text-slate-300 leading-relaxed">' + formatInline(escapeHtml(line)) + '</p>';
            }

            if (inTable) html += '</tbody></table></div>';
            if (inList) html += '</ul>';

            return html;
        }

        function submitDatabaseForm(e) {
            e.preventDefault();
            const idVal = document.getElementById('db-conn-id').value;
            const payload = {
                id: idVal ? parseInt(idVal, 10) : 0,
                name: document.getElementById('db-conn-name').value.trim(),
                driver: document.getElementById('db-conn-driver').value.trim(),
                connection_string: document.getElementById('db-conn-str').value.trim(),
                description: document.getElementById('db-conn-desc').value.trim(),
                max_open_conns: parseInt(document.getElementById('db-conn-max-open').value, 10) || 10,
                max_idle_conns: parseInt(document.getElementById('db-conn-max-idle').value, 10) || 5
            };

            fetch('/api/settings/databases/save', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify(payload)
            })
            .then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                return r.json();
            })
            .then(res => {
                if (idVal) {
                    const numId = parseInt(idVal, 10);
                    if (numId > 0 && savedDbTestStatuses[numId]) {
                        delete savedDbTestStatuses[numId];
                        try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                    }
                }
                closeDatabaseModal();
                loadSavedDatabases();
            })
            .catch(err => {
                alert('Save failed: ' + err.message);
            });
        }

        function testModalDatabaseConnection() {
            const driver = document.getElementById('db-conn-driver').value.trim();
            const connStr = document.getElementById('db-conn-str').value.trim();
            const resBox = document.getElementById('db-test-result');
            const btn = document.getElementById('btn-modal-test-db');

            if (!connStr) {
                alert('Please enter a connection string to test.');
                return;
            }

            btn.textContent = 'Testing...';
            resBox.className = 'text-xs p-2.5 rounded border bg-slate-950 border-slate-700 text-slate-300';
            resBox.textContent = 'Pinging database...';
            resBox.classList.remove('hidden');

            fetch('/api/settings/databases/test', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify({ driver: driver, connection_string: connStr })
            })
            .then(r => r.json())
            .then(res => {
                btn.textContent = '⚡ Test Ping';
                if (res.success) {
                    resBox.className = 'text-xs p-2.5 rounded border bg-emerald-950/60 border-emerald-700/60 text-emerald-300';
                    resBox.textContent = '✓ ' + res.message;
                    const idVal = document.getElementById('db-conn-id').value;
                    if (idVal) {
                        const numId = parseInt(idVal, 10);
                        if (numId > 0) {
                            savedDbTestStatuses[numId] = { success: true, latency: res.latency };
                            try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                        }
                    }
                } else {
                    resBox.className = 'text-xs p-2.5 rounded border bg-rose-950/60 border-rose-700/60 text-rose-300';
                    resBox.textContent = '✕ ' + res.error;
                    const idVal = document.getElementById('db-conn-id').value;
                    if (idVal) {
                        const numId = parseInt(idVal, 10);
                        if (numId > 0) {
                            savedDbTestStatuses[numId] = { success: false, error: res.error };
                            try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                        }
                    }
                }
            })
            .catch(err => {
                btn.textContent = '⚡ Test Ping';
                resBox.className = 'text-xs p-2.5 rounded border bg-rose-950/60 border-rose-700/60 text-rose-300';
                resBox.textContent = '✕ Error: ' + err.message;
            });
        }

        function testSavedDatabase(id) {
            const statusEl = document.getElementById('test-status-' + id);
            const btn = document.getElementById('test-btn-' + id);
            const driverBadge = document.getElementById('driver-badge-' + id);
            if (btn) btn.textContent = '...';
            if (driverBadge) {
                driverBadge.classList.add('animate-pulse');
            }
            if (statusEl) {
                statusEl.className = 'text-[10px] text-right mt-1 text-slate-400';
                statusEl.textContent = 'Pinging...';
                statusEl.classList.remove('hidden');
            }

            fetch('/api/settings/databases/test', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify({ id: id })
            })
            .then(r => r.json())
            .then(res => {
                if (btn) btn.textContent = '⚡ Test';
                if (driverBadge) driverBadge.classList.remove('animate-pulse');
                if (res.success) {
                    savedDbTestStatuses[id] = { success: true, latency: res.latency };
                    try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                    if (driverBadge) {
                        driverBadge.className = 'px-2 py-0.5 rounded text-[10px] font-mono border bg-emerald-950/80 text-emerald-300 border-emerald-700/60';
                        driverBadge.title = 'Verified connection (' + (res.latency ? res.latency + 'ms' : 'connected') + ')';
                    }
                    if (statusEl) {
                        statusEl.className = 'text-[10px] text-right mt-1 text-emerald-400 font-medium';
                        statusEl.textContent = '✓ ' + (res.latency ? res.latency + 'ms' : 'Connected');
                        statusEl.title = 'Connected successfully';
                        statusEl.classList.remove('hidden');
                    }
                } else {
                    savedDbTestStatuses[id] = { success: false, error: res.error, latency: res.latency };
                    try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                    if (driverBadge) {
                        driverBadge.className = 'px-2 py-0.5 rounded text-[10px] font-mono border bg-rose-950/80 text-rose-300 border-rose-700/60';
                        driverBadge.title = 'Connection failed: ' + (res.error || 'Connection failed');
                    }
                    if (statusEl) {
                        statusEl.className = 'text-[10px] text-right mt-1 text-rose-400 font-medium';
                        statusEl.textContent = '✕ Ping failed';
                        statusEl.title = res.error || 'Connection failed';
                        statusEl.classList.remove('hidden');
                    }
                }
            })
            .catch(err => {
                if (btn) btn.textContent = '⚡ Test';
                if (driverBadge) driverBadge.classList.remove('animate-pulse');
                savedDbTestStatuses[id] = { success: false, error: err.message };
                try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                if (driverBadge) {
                    driverBadge.className = 'px-2 py-0.5 rounded text-[10px] font-mono border bg-rose-950/80 text-rose-300 border-rose-700/60';
                    driverBadge.title = 'Connection error: ' + err.message;
                }
                if (statusEl) {
                    statusEl.className = 'text-[10px] text-right mt-1 text-rose-400 font-medium';
                    statusEl.textContent = '✕ ' + err.message;
                    statusEl.title = err.message;
                    statusEl.classList.remove('hidden');
                }
            });
        }

        function deleteSavedDatabase(id, name) {
            if (!confirm('Are you sure you want to delete database connection "' + name + '"?')) return;

            fetch('/api/settings/databases/delete', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                },
                body: JSON.stringify({ id: id })
            })
            .then(r => {
                if (!r.ok) return r.text().then(t => { throw new Error(t); });
                return r.json();
            })
            .then(() => {
                delete savedDbTestStatuses[id];
                try { localStorage.setItem('flow_builder_db_test_statuses', JSON.stringify(savedDbTestStatuses)); } catch(e) {}
                loadSavedDatabases();
            })
            .catch(err => {
                alert('Delete failed: ' + err.message);
            });
        }

        let sectionScrollDebounceTimer = null;
        function handleCanvasScroll() {
            if (sectionScrollDebounceTimer) return;
            sectionScrollDebounceTimer = setTimeout(function() {
                sectionScrollDebounceTimer = null;
                updateActiveSectionFromScroll();
            }, 50);
        }

        function initSectionNavigation() {
            const canvas = document.getElementById('canvas-content');
            if (canvas) {
                canvas.removeEventListener('scroll', handleCanvasScroll);
                canvas.addEventListener('scroll', handleCanvasScroll, { passive: true });
            }

            const rawHash = (window.location.hash || '').replace('#section-', '').replace('#', '');
            if (rawHash && ['variables', 'databases', 'preflight', 'flow'].includes(rawHash)) {
                highlightSectionNav(rawHash);
                setTimeout(function() {
                    navigateToSection(rawHash);
                }, 100);
            } else {
                updateActiveSectionFromScroll();
            }
        }

        // =========================================================================
        // EXECUTION LOGS & TELEMETRY PAGE
        // =========================================================================
        let logState = {
            databases: [],
            selectedDbId: null,
            runs: [],
            filteredRuns: [],
            selectedRunId: null,
            events: [],
            selectedEvent: null
        };

        function initLogPage() {
            loadLogDatabases();
        }

        function loadLogDatabases() {
            fetch('/api/settings/databases')
                .then(function(res) { return res.json(); })
                .then(function(data) {
                    logState.databases = Array.isArray(data) ? data : [];
                    const select = document.getElementById('log-db-select');
                    if (!select) return;
                    select.innerHTML = '<option value="">Select a database...</option>';
                    logState.databases.forEach(function(db) {
                        const opt = document.createElement('option');
                        opt.value = db.id;
                        opt.textContent = db.name + ' (' + db.driver + ')';
                        select.appendChild(opt);
                    });

                    const savedDbId = localStorage.getItem('flow_log_selected_db');
                    if (savedDbId && logState.databases.some(function(d) { return String(d.id) === String(savedDbId); })) {
                        select.value = savedDbId;
                        onLogDatabaseChanged(savedDbId);
                    } else if (logState.databases.length > 0) {
                        select.value = logState.databases[0].id;
                        onLogDatabaseChanged(logState.databases[0].id);
                    } else {
                        renderEmptyLogRuns('No saved database connections found. Go to Settings to add a connection profile.');
                    }
                })
                .catch(function(err) {
                    console.error('Failed to load databases for logs:', err);
                });
        }

        function onLogDatabaseChanged(dbId) {
            logState.selectedDbId = dbId;
            logState.selectedRunId = null;
            logState.events = [];
            resetEventsPanel();

            if (!dbId) {
                localStorage.removeItem('flow_log_selected_db');
                const badge = document.getElementById('log-selected-db-badge');
                if (badge) badge.classList.add('hidden');
                renderEmptyLogRuns('Select a database above to load pipeline runs.');
                return;
            }

            localStorage.setItem('flow_log_selected_db', dbId);
            const db = logState.databases.find(function(d) { return String(d.id) === String(dbId); });
            const badge = document.getElementById('log-selected-db-badge');
            if (badge && db) {
                badge.textContent = db.name + ' [' + db.driver + ']';
                badge.classList.remove('hidden');
            }

            refreshLogRuns();
        }

        function refreshLogRuns() {
            if (!logState.selectedDbId) return;
            const tbody = document.getElementById('log-runs-tbody');
            if (tbody) {
                tbody.innerHTML = '<tr><td colspan="6" class="p-8 text-center text-slate-400">Loading pipeline runs...</td></tr>';
            }

            fetch('/api/logs/runs?db_id=' + encodeURIComponent(logState.selectedDbId))
                .then(function(res) { return res.json(); })
                .then(function(data) {
                    if (!data.success) {
                        renderEmptyLogRuns('Error querying runs: ' + escapeHtml(data.error || 'Unknown error'));
                        return;
                    }
                    if (data.table_exists === false) {
                        renderEmptyLogRuns(data.message || 'Table pipeline_runs does not exist in this database yet.');
                        return;
                    }

                    logState.runs = data.runs || [];
                    filterLogRuns();

                    if (logState.runs.length > 0 && !logState.selectedRunId) {
                        selectLogRun(logState.runs[0].run_id);
                    }
                })
                .catch(function(err) {
                    renderEmptyLogRuns('Failed to fetch runs: ' + escapeHtml(err.message));
                });
        }

        function filterLogRuns() {
            const searchInput = document.getElementById('log-runs-search');
            const search = (searchInput ? searchInput.value : '').toLowerCase().trim();
            const statusFilterInput = document.getElementById('log-runs-status-filter');
            const statusFilter = (statusFilterInput ? statusFilterInput.value : 'all').toLowerCase();

            logState.filteredRuns = logState.runs.filter(function(r) {
                if (statusFilter !== 'all' && (r.status || '').toLowerCase() !== statusFilter) {
                    return false;
                }
                if (search) {
                    const haystack = ((r.run_id || '') + ' ' + (r.file_path || '') + ' ' + (r.config_path || '') + ' ' + (r.user_name || '') + ' ' + (r.hostname || '') + ' ' + (r.error_message || '') + ' ' + (r.spid || '')).toLowerCase();
                    if (!haystack.includes(search)) return false;
                }
                return true;
            });

            const badge = document.getElementById('log-runs-count-badge');
            if (badge) badge.textContent = logState.filteredRuns.length + ' of ' + logState.runs.length + ' Runs';

            renderLogRunsTable(logState.filteredRuns);
        }

        function renderEmptyLogRuns(message) {
            const tbody = document.getElementById('log-runs-tbody');
            if (!tbody) return;
            tbody.innerHTML = '<tr><td colspan="7" class="p-8 text-center text-slate-400">' + escapeHtml(message) + '</td></tr>';
            const badge = document.getElementById('log-runs-count-badge');
            if (badge) badge.textContent = '0 Runs';
        }

        function formatDuration(ms) {
            if (!ms || ms <= 0) return '0ms';
            if (ms < 1000) return ms + 'ms';
            if (ms < 60000) return (ms / 1000).toFixed(2) + 's';
            const mins = Math.floor(ms / 60000);
            const secs = ((ms % 60000) / 1000).toFixed(1);
            return mins + 'm ' + secs + 's';
        }

        function formatTimestamp(ts) {
            if (!ts) return '-';
            try {
                const d = new Date(ts);
                return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' }) + ' ' + d.toLocaleDateString();
            } catch (e) {
                return String(ts);
            }
        }

        function renderLogRunsTable(runs) {
            const tbody = document.getElementById('log-runs-tbody');
            if (!tbody) return;

            if (!runs || runs.length === 0) {
                tbody.innerHTML = '<tr><td colspan="7" class="p-8 text-center text-slate-500">No matching pipeline runs found.</td></tr>';
                return;
            }

            tbody.innerHTML = runs.map(function(run) {
                const isSelected = run.run_id === logState.selectedRunId;
                const statusLower = (run.status || '').toLowerCase();
                const statusClass = statusLower === 'succeeded' || statusLower === 'success'
                    ? 'bg-emerald-950/60 text-emerald-300 border-emerald-700/50' 
                    : (statusLower === 'failed' || statusLower === 'failure' ? 'bg-rose-950/60 text-rose-300 border-rose-700/50' : 'bg-amber-950/60 text-amber-300 border-amber-700/50');
                const selectedClass = isSelected ? 'bg-blue-950/40 border-l-4 border-l-blue-500 ring-1 ring-blue-500/30' : 'hover:bg-slate-800/60 cursor-pointer';
                const fileBaseName = (run.file_path || '-').split(/[\\\/]/).pop();

                return '<tr class="relative transition-colors ' + selectedClass + '">' +
                    '<td class="p-2.5 whitespace-nowrap">' +
                        '<span class="px-2 py-0.5 text-[10px] font-bold rounded border uppercase ' + statusClass + '">' + escapeHtml(run.status || 'unknown') + '</span>' +
                    '</td>' +
                    '<td class="p-2.5 font-mono text-xs text-blue-400 font-semibold truncate max-w-[120px]" title="' + escapeHtml(run.run_id) + '">' +
                        '<button type="button" aria-current="' + isSelected + '" onclick="selectLogRun(\'' + escapeHtml(run.run_id) + '\')" class="absolute inset-0 w-full h-full focus-visible:outline focus-visible:outline-2 focus-visible:outline-blue-500"><span class="sr-only">Select run ' + escapeHtml(run.run_id) + '</span></button>' +
                        escapeHtml(run.run_id) +
                    '</td>' +
                    '<td class="p-2.5 truncate max-w-[140px]" title="' + escapeHtml(run.file_path || '-') + '">' +
                        '<span class="text-slate-200 font-medium">' + escapeHtml(fileBaseName) + '</span>' +
                        '<span class="block text-[10px] text-slate-500 truncate">' + escapeHtml(run.file_path || '-') + '</span>' +
                    '</td>' +
                    '<td class="p-2.5 whitespace-nowrap text-slate-400 text-[11px]">' +
                        formatTimestamp(run.started_at) +
                    '</td>' +
                    '<td class="p-2.5 whitespace-nowrap text-slate-300 font-mono text-[11px]">' +
                        formatDuration(run.duration_ms) +
                    '</td>' +
                    '<td class="p-2.5 whitespace-nowrap text-slate-300 font-mono text-[11px]">' +
                        (run.spid ? '<span class="text-amber-400 font-semibold">' + escapeHtml(run.spid) + '</span>' : '<span class="text-slate-600">-</span>') +
                    '</td>' +
                    '<td class="p-2.5 truncate max-w-[110px] text-slate-400 text-[11px]" title="' + escapeHtml(run.user_name || '') + '@' + escapeHtml(run.hostname || '') + '">' +
                        escapeHtml(run.user_name || '-') + '<span class="text-slate-600">@</span>' + escapeHtml(run.hostname || '-') +
                    '</td>' +
                '</tr>';
            }).join('');
        }

        function selectLogRun(runId) {
            const focusedRun = document.activeElement && document.activeElement.closest('#log-runs-tbody');
            logState.selectedRunId = runId;
            renderLogRunsTable(logState.filteredRuns);
            if (focusedRun) {
                const selectedButton = document.querySelector('#log-runs-tbody button[aria-current="true"]');
                if (selectedButton) selectedButton.focus();
            }

            const run = logState.runs.find(function(r) { return r.run_id === runId; });
            updateActiveRunSummary(run);
            loadLogEvents(runId);
        }

        function updateActiveRunSummary(run) {
            const container = document.getElementById('log-active-run-summary');
            if (!container) return;
            if (!run) {
                container.classList.add('hidden');
                return;
            }
            container.classList.remove('hidden');

            const statusBadge = document.getElementById('active-run-status-badge');
            if (statusBadge) {
                const statusLower = (run.status || '').toLowerCase();
                statusBadge.textContent = (run.status || 'UNKNOWN').toUpperCase();
                statusBadge.className = 'px-2 py-0.5 text-[10px] font-bold rounded uppercase ' +
                    (statusLower === 'succeeded' || statusLower === 'success'
                        ? 'bg-emerald-950/60 text-emerald-300 border border-emerald-700/50'
                        : 'bg-rose-950/60 text-rose-300 border border-rose-700/50');
            }

            const idDisplay = document.getElementById('active-run-id-display');
            if (idDisplay) idDisplay.textContent = run.run_id;

            const timeDisplay = document.getElementById('active-run-time-display');
            if (timeDisplay) {
                timeDisplay.textContent = 'Started: ' + formatTimestamp(run.started_at) + ' • Duration: ' + formatDuration(run.duration_ms);
            }

            const spidDisplay = document.getElementById('active-run-spid-display');
            if (spidDisplay) {
                spidDisplay.textContent = (run.spid !== undefined && run.spid !== null && run.spid !== 0) ? run.spid : '-';
            }

            const dbUserDisplay = document.getElementById('active-run-db-user-display');
            if (dbUserDisplay) {
                dbUserDisplay.textContent = run.db_user_name || run.database_user_name || '-';
            }

            const errorBox = document.getElementById('active-run-error-box');
            if (errorBox) {
                if (run.error_message || run.error_class) {
                    errorBox.textContent = (run.error_class ? run.error_class + ': ' : '') + run.error_message;
                    errorBox.classList.remove('hidden');
                } else {
                    errorBox.classList.add('hidden');
                }
            }
        }

        function resetEventsPanel() {
            const summary = document.getElementById('log-active-run-summary');
            if (summary) summary.classList.add('hidden');
            const tbody = document.getElementById('log-events-tbody');
            if (tbody) {
                tbody.innerHTML = '<tr><td colspan="9" class="p-8 text-center text-slate-500">Select a pipeline run on the left to inspect its events.</td></tr>';
            }
            const badge = document.getElementById('log-events-count-badge');
            if (badge) badge.textContent = '0 Events';
        }

        function loadLogEvents(runId) {
            if (!logState.selectedDbId || !runId) return;
            const tbody = document.getElementById('log-events-tbody');
            if (tbody) {
                tbody.innerHTML = '<tr><td colspan="9" class="p-8 text-center text-slate-400">Loading step events for run...</td></tr>';
            }

            fetch('/api/logs/events?db_id=' + encodeURIComponent(logState.selectedDbId) + '&run_id=' + encodeURIComponent(runId))
                .then(function(res) { return res.json(); })
                .then(function(data) {
                    if (!data.success) {
                        renderEmptyLogEvents('Error querying events: ' + escapeHtml(data.error || 'Unknown error'));
                        return;
                    }
                    if (data.table_exists === false) {
                        renderEmptyLogEvents(data.message || 'Table pipeline_events does not exist in this database yet.');
                        return;
                    }

                    logState.events = data.events || [];
                    renderLogEventsTable(logState.events);
                })
                .catch(function(err) {
                    renderEmptyLogEvents('Failed to fetch events: ' + escapeHtml(err.message));
                });
        }

        function renderEmptyLogEvents(message) {
            const tbody = document.getElementById('log-events-tbody');
            if (!tbody) return;
            tbody.innerHTML = '<tr><td colspan="9" class="p-8 text-center text-slate-400">' + escapeHtml(message) + '</td></tr>';
            const badge = document.getElementById('log-events-count-badge');
            if (badge) badge.textContent = '0 Events';
        }

        function renderLogEventsTable(events) {
            const tbody = document.getElementById('log-events-tbody');
            if (!tbody) return;

            const badge = document.getElementById('log-events-count-badge');
            if (badge) badge.textContent = events.length + ' Events';

            let totalRead = 0, totalWritten = 0, totalAffected = 0;
            events.forEach(function(e) {
                totalRead += (e.rows_read || 0);
                totalWritten += (e.rows_written || 0);
                totalAffected += (e.rows_affected || 0);
            });
            const readEl = document.getElementById('sum-rows-read');
            if (readEl) readEl.textContent = totalRead.toLocaleString();
            const writtenEl = document.getElementById('sum-rows-written');
            if (writtenEl) writtenEl.textContent = totalWritten.toLocaleString();
            const affectedEl = document.getElementById('sum-rows-affected');
            if (affectedEl) affectedEl.textContent = totalAffected.toLocaleString();

            if (!events || events.length === 0) {
                tbody.innerHTML = '<tr><td colspan="9" class="p-8 text-center text-slate-500">No events found for this run.</td></tr>';
                return;
            }

            tbody.innerHTML = events.map(function(evt) {
                const statusLower = (evt.status || '').toLowerCase();
                const statusClass = statusLower === 'success' || statusLower === 'succeeded'
                    ? 'bg-emerald-950/60 text-emerald-300 border-emerald-700/50'
                    : (statusLower === 'failure' || statusLower === 'failed'
                        ? 'bg-rose-950/60 text-rose-300 border-rose-700/50'
                        : 'bg-slate-800 text-slate-300 border-slate-700');

                const rowsDisplay = [];
                if (evt.rows_read > 0) rowsDisplay.push('R:' + evt.rows_read);
                if (evt.rows_written > 0) rowsDisplay.push('W:' + evt.rows_written);
                if (evt.rows_affected > 0) rowsDisplay.push('A:' + evt.rows_affected);
                const rowsText = rowsDisplay.length > 0 ? rowsDisplay.join(' ') : '-';

                return '<tr class="hover:bg-slate-800/50 transition-colors">' +
                    '<td class="p-2.5 font-mono text-slate-400 text-xs">' + evt.sequence_num + '</td>' +
                    '<td class="p-2.5 whitespace-nowrap text-slate-400 text-[11px]">' + formatTimestamp(evt.occurred_at) + '</td>' +
                    '<td class="p-2.5 font-mono text-xs text-white font-semibold truncate max-w-[110px]" title="' + escapeHtml(evt.node_id || '-') + '">' + escapeHtml(evt.node_id || '-') + '</td>' +
                    '<td class="p-2.5 whitespace-nowrap"><span class="px-1.5 py-0.5 text-[10px] font-mono rounded bg-slate-800 text-slate-300">' + escapeHtml(evt.node_kind || '-') + '</span></td>' +
                    '<td class="p-2.5 whitespace-nowrap text-slate-300 text-xs">' + escapeHtml(evt.event_type || '-') + '</td>' +
                    '<td class="p-2.5 whitespace-nowrap"><span class="px-2 py-0.5 text-[10px] font-bold rounded border uppercase ' + statusClass + '">' + escapeHtml(evt.status || '-') + '</span></td>' +
                    '<td class="p-2.5 whitespace-nowrap text-center font-mono text-[11px] text-amber-400">' + (evt.spid ? escapeHtml(evt.spid) : '<span class="text-slate-600">-</span>') + '</td>' +
                    '<td class="p-2.5 whitespace-nowrap text-right font-mono text-[11px] text-cyan-300">' + escapeHtml(rowsText) + '</td>' +
                    '<td class="p-2.5 text-center">' +
                        '<button type="button" onclick="openEventDetailModal(' + evt.sequence_num + ')" class="px-2 py-1 text-[11px] font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded transition cursor-pointer" title="View details">' +
                            '🔍 Detail' +
                        '</button>' +
                    '</td>' +
                '</tr>';
            }).join('');
        }

        function openEventDetailModal(sequenceNum) {
            const evt = logState.events.find(function(e) { return e.sequence_num === sequenceNum; });
            if (!evt) return;
            logState.selectedEvent = evt;

            const seqEl = document.getElementById('event-detail-seq');
            if (seqEl) seqEl.textContent = 'Seq #' + evt.sequence_num;
            const nodeEl = document.getElementById('event-detail-node');
            if (nodeEl) nodeEl.textContent = evt.node_id || '-';
            const kindEl = document.getElementById('event-detail-kind');
            if (kindEl) kindEl.textContent = evt.node_kind || '-';
            const typeEl = document.getElementById('event-detail-type');
            if (typeEl) typeEl.textContent = evt.event_type || '-';
            const statusEl = document.getElementById('event-detail-status');
            if (statusEl) statusEl.textContent = evt.status || '-';
            const timeEl = document.getElementById('event-detail-time');
            if (timeEl) timeEl.textContent = evt.occurred_at || '-';
            const runIdEl = document.getElementById('event-detail-run-id');
            if (runIdEl) runIdEl.textContent = evt.run_id || '-';
            const execIdEl = document.getElementById('event-detail-exec-id');
            if (execIdEl) execIdEl.textContent = evt.execution_id || '-';
            const userEl = document.getElementById('event-detail-user');
            if (userEl) userEl.textContent = evt.os_user_name || evt.user_name || '-';
            const hostEl = document.getElementById('event-detail-host');
            if (hostEl) hostEl.textContent = evt.hostname || '-';
            const dbUserEl = document.getElementById('event-detail-db-user');
            if (dbUserEl) dbUserEl.textContent = evt.db_user_name || evt.database_user_name || '-';
            const spidEl = document.getElementById('event-detail-spid');
            if (spidEl) spidEl.textContent = (evt.spid !== undefined && evt.spid !== null && evt.spid !== 0) ? evt.spid : '-';
            const optEl = document.getElementById('event-detail-options');
            if (optEl) optEl.textContent = evt.options_path || '-';
            const readEl = document.getElementById('event-detail-read');
            if (readEl) readEl.textContent = (evt.rows_read || 0).toLocaleString();
            const writtenEl = document.getElementById('event-detail-written');
            if (writtenEl) writtenEl.textContent = (evt.rows_written || 0).toLocaleString();
            const affectedEl = document.getElementById('event-detail-affected');
            if (affectedEl) affectedEl.textContent = (evt.rows_affected || 0).toLocaleString();

            const errBox = document.getElementById('event-detail-error-box');
            const errText = document.getElementById('event-detail-error-text');
            if (errBox && errText) {
                if (evt.error_message) {
                    errText.textContent = evt.error_message;
                    errBox.classList.remove('hidden');
                } else {
                    errBox.classList.add('hidden');
                }
            }

            const outBox = document.getElementById('event-detail-output-box');
            const outText = document.getElementById('event-detail-output-text');
            if (outBox && outText) {
                if (evt.node_output) {
                    outText.textContent = evt.node_output;
                    outBox.classList.remove('hidden');
                } else {
                    outBox.classList.add('hidden');
                }
            }

            const rawEl = document.getElementById('event-detail-raw-json');
            if (rawEl) rawEl.textContent = JSON.stringify(evt, null, 2);
            const modalEl = document.getElementById('event-detail-modal');
            if (modalEl) modalEl.classList.remove('hidden');
        }

        function closeEventDetailModal() {
            const modalEl = document.getElementById('event-detail-modal');
            if (modalEl) modalEl.classList.add('hidden');
        }

        window.addEventListener('hashchange', function() {
            const rawHash = (window.location.hash || '').replace('#section-', '').replace('#', '');
            if (rawHash && ['variables', 'databases', 'preflight', 'flow'].includes(rawHash)) {
                navigateToSection(rawHash);
            }
        });

        document.addEventListener('DOMContentLoaded', () => {
            loadSavedTheme();
            initSortables();
            updatePreview();
            populateQuickFilesList();
            initSectionNavigation();
            initXMLPreviewResizer();
        });
        document.body.addEventListener('htmx:afterSwap', () => {
            initSortables();
            updatePreview();
            initSectionNavigation();
        });
    </script>
</body>

</html>

`
