# P vs NP Lean 4 Proofs Index (`pequalnp.treedb.dev`)

Zero-server, instant browser search and Lean 4 proof explorer for [`open-goat/pequalnp-proofs`](https://github.com/open-goat/pequalnp-proofs) ([pequalnp.com](https://pequalnp.com)), powered by **TreeDB `TreeDB/readonly` WebAssembly (`~5.15 MiB` raw / `~1.4 MiB` gzip)** + **OPFS lazy HTTP `206 Range` caching**.

Indexes all complexity-theory tracks (`CircuitLowerBounds`, `Defs`, `Gct`, `Library`, `MetaComplexity`, `Outside`, `ProofComplexity`, `Search`) and `notes/*.md` nightly via GitHub Actions.

## Object-Storage Search Wrapper Layout

This repository wraps the shared **Object-Storage Search (`objsearch`)** contract introduced in [`tree-db/frontier-math#77`](https://github.com/tree-db/frontier-math/commit/ebbda719669ab7de54c3e037cf2ff339ac30bbe1):

| Layer | Path | Role |
| --- | --- | --- |
| Web config | `web/search.config.json` | Branding, `storeName`, URLs (`site`, `parent`, `repo`, `releaseTag`, `releaseApi`, `manifest`), facet/tab labels, `emptyState`, and `plugins: []` (no `lean-proof-graph`). |
| Web shell | `web/app.js`, `web/index.html` | `loadSearchConfig` / `applySearchConfig` / `resolveManifestUrl` / `isPluginEnabled` with relative manifest default and bounded timeout fallback. |
| Core contract | `tools/internal/objsearch/` | Stdlib-only `SearchConfig`, `Document`, `Adapter`, and `JSONLAdapter` synced from `tree-db/frontier-math@ebbda71` (zero `leanparse` imports, zero extra `go.mod` dependencies; ready to swap to a standalone `objsearch` module once extracted). |
| Corpus adapter | `tools/internal/searchdb/adapter.go` | `DefaultSearchConfig`, `LoadSearchConfig` (accepts canonical `objsearch.SearchConfig` or `web/search.config.json` envelope), and `DeclToDocument` seam. |
| CLI | `tools/treedb-index/main.go` | Optional `--config <file>` flag on `build` and `stats`; `stats` attaches `config` metadata from `objsearch`. |
| Tests | `tools/internal/searchdb/adapter_test.go`, `web/test/search-config.test.mjs` | Fixture test covering `open-goat/pequalnp-proofs` tracks + `notes/*.md` through `objsearch` and Node tests for config loading, fallback, branding/facets/URLs, and plugin gating. |

## Migration Delta for `tree-db/lean-us-law-index`

To migrate `tree-db/lean-us-law-index` mechanically onto the same `objsearch` + `search.config.json` wrapper:

1. **Add `web/search.config.json`**: set `id`, `storeName`, `branding`, `urls` (`site`, `parent`, `repo`, `releaseTag`, `releaseApi`, relative `manifest`), corpus-specific `facets`/`tabs`/`emptyState`, and `plugins: []`.
2. **Wire `web/app.js` + `web/index.html`**: add `loadSearchConfig`, `applySearchConfig`, `resolveManifestUrl`, and `isPluginEnabled` (replacing hardcoded `STORE_NAME`, `MANIFEST_URL`, `GITHUB_REPO_URL`, `GITHUB_RELEASE_TAG_URL`, `GITHUB_RELEASE_API`); add minimal element IDs (`header-repo-link`, `header-parent-link`, `empty-state-title`, `empty-state-desc`); await `loadSearchConfig()` before `hydrateAndBoot()`.
3. **Sync `tools/internal/objsearch/`** (or import the standalone module once extracted) — stdlib-only, zero `go.mod` changes.
4. **Add `tools/internal/searchdb/adapter.go`**: implement `DefaultSearchConfig`, `LoadSearchConfig`, and the domain-to-`objsearch.Document` adapter; expose `Config *objsearch.SearchConfig` on `StatsResult`.
5. **Wire `--config` in `tools/treedb-index/main.go`**: validate `--config` in `build` and attach resolved config in `stats`.
6. **Add verification tests**: `web/test/search-config.test.mjs` and a small corpus fixture test verifying records load through `objsearch.JSONLAdapter` with `web/search.config.json`.

## Verification

```bash
cd tools && go vet ./... && go test -race ./...
node --test web/test/*.test.mjs
```
