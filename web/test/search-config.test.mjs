import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import vm from "node:vm";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(__dirname, "..");
const appSource = fs.readFileSync(path.join(webDir, "app.js"), "utf8");
const configSource = fs.readFileSync(path.join(webDir, "search.config.json"), "utf8");

function makeEl(id, tag = "div") {
  const attrs = new Map();
  const listeners = new Map();
  return {
    id,
    tagName: tag.toUpperCase(),
    textContent: "",
    innerHTML: "",
    value: "",
    href: "",
    title: "",
    hidden: false,
    disabled: false,
    checked: false,
    style: { setProperty() {}, removeProperty() {} },
    dataset: {},
    className: "",
    classList: {
      add() {},
      remove() {},
      toggle() {},
      contains() { return false; },
    },
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, []);
      listeners.get(type).push(fn);
    },
    removeEventListener() {},
    appendChild() {},
    replaceChildren() {},
    querySelector() { return null; },
    querySelectorAll() { return []; },
    closest() { return null; },
    focus() {},
    blur() {},
    getContext() {
      return {
        clearRect() {},
        fillRect() {},
        scale() {},
        save() {},
        restore() {},
        beginPath() {},
        rect() {},
        fill() {},
      };
    },
    getBoundingClientRect() { return { width: 100, height: 14, top: 0, left: 0 }; },
  };
}

function loadAppForConfig(fetchImpl, { href = "https://pequalnp.treedb.dev/", autoReplyWorker = false } = {}) {
  const elements = new Map();
  const getEl = (id) => {
    if (!elements.has(id)) elements.set(id, makeEl(id));
    return elements.get(id);
  };

  const facetLabels = {
    lab: makeEl("lab-label", "span"),
    area: makeEl("area-label", "span"),
    kind: makeEl("kind-label", "span"),
    sort: makeEl("sort-label", "label"),
  };

  const areaGroup = {
    querySelector(sel) { return sel === ".facet-group-label" ? facetLabels.area : null; },
  };
  const kindGroup = {
    querySelector(sel) { return sel === ".facet-group-label" ? facetLabels.kind : null; },
  };
  getEl("area-facets").closest = (sel) => (sel === ".facet-group" ? areaGroup : null);
  getEl("kind-facets").closest = (sel) => (sel === ".facet-group" ? kindGroup : null);

  const metaDesc = makeEl("meta-desc", "meta");
  const documentListeners = new Map();
  const documentObj = {
    title: "",
    body: { dataset: {} },
    documentElement: { dataset: {}, style: { colorScheme: "" } },
    visibilityState: "visible",
    getElementById: getEl,
    querySelector(sel) {
      if (sel === 'meta[name="description"]') return metaDesc;
      if (sel === "#lab-facet-group .facet-group-label") return facetLabels.lab;
      if (sel === 'label[for="sort-select"]') return facetLabels.sort;
      return makeEl(sel);
    },
    querySelectorAll() { return []; },
    createElement(tag) { return makeEl(`dyn-${tag}`, tag); },
    addEventListener(type, fn) {
      if (!documentListeners.has(type)) documentListeners.set(type, []);
      documentListeners.get(type).push(fn);
    },
  };

  const workers = [];
  const workerMessages = [];
  class MockWorker {
    constructor() {
      this.onmessage = null;
      this.onerror = null;
      this.terminated = false;
      this.messages = [];
      workers.push(this);
    }
    postMessage(msg) {
      this.messages.push(msg);
      workerMessages.push(msg);
      if (autoReplyWorker && msg && msg.id != null) {
        queueMicrotask(() => {
          if (this.terminated || typeof this.onmessage !== "function") return;
          if (msg.op === "hydrate") {
            this.onmessage({ data: { id: msg.id, ok: true, result: { cached: true, mode: "full-pack", manifest: { pack_sha256: "sha-v1", total_decls: 1, total_files: 1 } } } });
          } else if (msg.op === "stats") {
            this.onmessage({ data: { id: msg.id, ok: true, result: { manifest: { pack_sha256: "sha-v1", total_decls: 1, total_files: 1 }, labs: [], areas: [], kinds: [] } } });
          } else {
            this.onmessage({ data: { id: msg.id, ok: true, result: {} } });
          }
        });
      }
    }
    terminate() {
      this.terminated = true;
    }
  }

  const windowObj = {
    location: { href, search: "", hash: "", pathname: new URL(href).pathname },
    history: { replaceState() {}, pushState() {} },
    devicePixelRatio: 1,
    innerWidth: 1280,
    matchMedia() { return { matches: false, addEventListener() {} }; },
    addEventListener() {},
    removeEventListener() {},
    requestAnimationFrame() { return 1; },
    cancelAnimationFrame() {},
    dispatchEvent() {},
    Worker: MockWorker,
  };

  let nowMs = 1_000_000;
  const FakeDate = class extends Date {
    static now() { return nowMs; }
  };

  const sandbox = {
    window: windowObj,
    document: documentObj,
    navigator: { clipboard: { writeText: async () => {} } },
    localStorage: { getItem: () => null, setItem() {} },
    location: windowObj.location,
    history: windowObj.history,
    Worker: MockWorker,
    AbortController,
    URL,
    URLSearchParams,
    Date: FakeDate,
    CustomEvent: class CustomEvent { constructor(t, o) { this.type = t; this.detail = o?.detail; } },
    performance: { now: () => 0 },
    console,
    setTimeout,
    clearTimeout,
    setInterval,
    clearInterval,
    fetch: fetchImpl,
  };

  vm.runInNewContext(appSource, sandbox, { filename: "web/app.js" });
  return {
    loadSearchConfig: windowObj.loadSearchConfig,
    applySearchConfig: windowObj.applySearchConfig,
    resolveManifestUrl: windowObj.resolveManifestUrl,
    isPluginEnabled: windowObj.isPluginEnabled,
    documentObj,
    metaDesc,
    facetLabels,
    getEl,
    workers,
    workerMessages,
    advanceNow(ms) { nowMs += ms; },
    dispatchDocumentEvent(type) {
      for (const fn of documentListeners.get(type) || []) {
        fn();
      }
    },
  };
}

test("search.config.json has valid schema and required pequalnp-index keys", () => {
  const config = JSON.parse(configSource);
  assert.equal(config.schemaVersion, 1);
  assert.equal(config.id, "pequalnp-index");
  assert.equal(config.storeName, "formal-papers-v1");

  assert.equal(config.urls.site, "https://pequalnp.treedb.dev");
  assert.equal(config.urls.repo, "https://github.com/open-goat/pequalnp-proofs");
  assert.equal(config.urls.manifest, "./release/manifest.json");

  for (const key of ["title", "shortName", "ariaLabel", "poweredBy", "description"]) {
    assert.equal(typeof config.branding[key], "string", `branding.${key} must be a string`);
    assert.ok(config.branding[key].length > 0, `branding.${key} must be non-empty`);
  }

  for (const key of ["lab", "area", "kind", "sort"]) {
    assert.equal(typeof config.facets[key], "string", `facets.${key} must be a string`);
    assert.ok(config.facets[key].length > 0, `facets.${key} must be non-empty`);
  }

  for (const key of ["title", "description", "actionLabel"]) {
    assert.equal(typeof config.emptyState[key], "string", `emptyState.${key} must be a string`);
    assert.ok(config.emptyState[key].length > 0, `emptyState.${key} must be non-empty`);
  }

  assert.ok(Array.isArray(config.plugins));
  assert.deepEqual(config.plugins, []);
});

test("loadSearchConfig falls back cleanly on 404, network error, and timeout", async () => {
  const env404 = loadAppForConfig(async () => ({ ok: false, status: 404, json: async () => ({}) }));
  const cfg404 = await env404.loadSearchConfig();
  assert.equal(cfg404.id, "pequalnp-index");
  assert.equal(cfg404.urls.manifest, "./release/manifest.json");
  assert.deepEqual(Array.from(cfg404.plugins), []);

  const envErr = loadAppForConfig(async () => { throw new Error("network down"); });
  const cfgErr = await envErr.loadSearchConfig();
  assert.equal(cfgErr.id, "pequalnp-index");

  const envTimeout = loadAppForConfig((_url, init) => new Promise((_resolve, reject) => {
    if (init?.signal) {
      init.signal.addEventListener("abort", () => reject(new Error("aborted")));
    }
  }));
  const cfgTimeout = await envTimeout.loadSearchConfig("./search.config.json", { timeoutMs: 25 });
  assert.equal(cfgTimeout.id, "pequalnp-index");
});

test("startup awaits search.config.json and applies branding, URLs, facets, emptyState, and plugin gating", async () => {
  const fetched = [];
  const customCfg = {
    schemaVersion: 1,
    id: "custom-corpus",
    storeName: "custom-store-v9",
    branding: {
      title: "Custom Search Atlas",
      shortName: "Custom",
      ariaLabel: "Custom home",
      description: "Custom description",
    },
    urls: {
      repo: "https://github.com/example/custom-corpus",
      parent: "https://example.org",
      releaseTag: "https://github.com/example/custom-corpus/releases/latest",
      manifest: "./custom/manifest.json",
    },
    facets: {
      lab: "Corpus",
      area: "Topics",
      kind: "Record kind",
      sort: "Order",
    },
    emptyState: {
      title: "No records",
      description: "Broaden query.",
      actionLabel: "Reset",
    },
    plugins: [],
  };

  const env = loadAppForConfig(async (url) => {
    fetched.push(String(url));
    if (String(url).includes("search.config.json")) {
      return { ok: true, status: 200, json: async () => customCfg };
    }
    if (String(url).includes("custom/manifest.json")) {
      return { ok: true, status: 200, json: async () => ({ pack_file: "pack.tar.gz", total_decls: 1, total_files: 1 }) };
    }
    return { ok: false, status: 404, json: async () => ({}) };
  });

  // Allow microtasks from boot IIFE to settle.
  await new Promise((r) => setTimeout(r, 30));

  assert.equal(fetched[0], "./search.config.json");
  assert.equal(env.documentObj.title, "Custom Search Atlas");
  assert.equal(env.metaDesc.getAttribute("content"), "Custom description");
  assert.equal(env.getEl("brand-reset").textContent, "Custom");
  assert.equal(env.getEl("brand-reset").getAttribute("aria-label"), "Custom home");
  assert.equal(env.getEl("header-repo-link").href, "https://github.com/example/custom-corpus");
  assert.equal(env.getEl("header-parent-link").href, "https://example.org");
  assert.equal(env.facetLabels.lab.textContent, "Corpus");
  assert.equal(env.facetLabels.area.textContent, "Topics");
  assert.equal(env.facetLabels.kind.textContent, "Record kind");
  assert.equal(env.facetLabels.sort.textContent, "Order");
  assert.equal(env.getEl("empty-state-title").textContent, "No records");
  assert.equal(env.getEl("empty-state-desc").textContent, "Broaden query.");
  assert.equal(env.getEl("empty-clear-btn").textContent, "Reset");

  const hydrateMsg = env.workerMessages.find((m) => m.op === "hydrate");
  assert.ok(hydrateMsg, "expected hydrate RPC after config load");
  assert.equal(hydrateMsg.store, "custom-store-v9");
  assert.equal(hydrateMsg.manifestUrl, "https://pequalnp.treedb.dev/custom/manifest.json");

  assert.equal(env.isPluginEnabled("lean-proof-graph"), false);
  env.applySearchConfig({ id: "fm-array", plugins: ["lean-proof-graph"] });
  assert.equal(env.isPluginEnabled("lean-proof-graph"), true);
});

test("resolveManifestUrl preserves relative default for subdirectory deployments and allows overrides", () => {
  const env = loadAppForConfig(
    async () => ({ ok: false, status: 404, json: async () => ({}) }),
    { href: "https://example.org/pequalnp/index.html" }
  );
  assert.equal(
    env.resolveManifestUrl("./release/manifest.json", "https://example.org/pequalnp/index.html"),
    "https://example.org/pequalnp/release/manifest.json"
  );
  assert.equal(
    env.resolveManifestUrl("/release/manifest.json", "https://example.org/pequalnp/index.html"),
    "https://example.org/release/manifest.json"
  );
  assert.equal(
    env.resolveManifestUrl("https://cdn.example.org/manifest.json", "https://example.org/pequalnp/index.html"),
    "https://cdn.example.org/manifest.json"
  );
});

test("visibilitychange refresh replaces worker when refreshed config changes storeName", async () => {
  let version = 1;
  const env = loadAppForConfig(
    async (url) => {
      const s = String(url);
      if (s.includes("search.config.json")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            schemaVersion: 1,
            id: `corpus-v${version}`,
            storeName: `store-v${version}`,
            branding: {
              title: `Corpus v${version}`,
              shortName: `V${version}`,
              ariaLabel: `V${version} home`,
              description: `Description v${version}`,
            },
            urls: {
              manifest: `./release-v${version}/manifest.json`,
            },
            plugins: [],
          }),
        };
      }
      if (s.includes("manifest.json")) {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            pack_file: `pack-v${version}.tar.gz`,
            pack_sha256: `sha-v${version}`,
            total_decls: 1,
            total_files: 1,
          }),
        };
      }
      return { ok: false, status: 404, json: async () => ({}) };
    },
    { autoReplyWorker: true }
  );

  await new Promise((r) => setTimeout(r, 40));
  assert.equal(env.workers.length, 1);
  assert.equal(env.workers[0].terminated, false);
  assert.equal(env.workers[0].messages.find((m) => m.op === "hydrate")?.store, "store-v1");
  assert.equal(env.documentObj.title, "Corpus v1");

  // Simulate tab hidden for >3 minutes and a new config/store deployed.
  version = 2;
  env.documentObj.visibilityState = "hidden";
  env.dispatchDocumentEvent("visibilitychange");
  env.advanceNow(181_000);
  env.documentObj.visibilityState = "visible";
  env.dispatchDocumentEvent("visibilitychange");

  await new Promise((r) => setTimeout(r, 60));

  assert.equal(env.workers.length, 2, "expected a new worker to be created after storeName changed");
  assert.equal(env.workers[0].terminated, true, "expected previous worker to be terminated before switching stores");
  assert.equal(env.workers[1].terminated, false);
  const secondHydrate = env.workers[1].messages.find((m) => m.op === "hydrate");
  assert.ok(secondHydrate, "expected hydrate RPC on replacement worker");
  assert.equal(secondHydrate.store, "store-v2");
  assert.equal(secondHydrate.manifestUrl, "https://pequalnp.treedb.dev/release-v2/manifest.json");
  assert.equal(env.documentObj.title, "Corpus v2");
});
