package searchdb

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/snissn/pequalnp-index/tools/internal/objsearch"
)

func TestLoadSearchConfigWebEnvelope(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "..", "web", "search.config.json")
	cfg, err := LoadSearchConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadSearchConfig(%q): %v", cfgPath, err)
	}
	if cfg.ID != "pequalnp-index" {
		t.Fatalf("cfg.ID = %q, want pequalnp-index", cfg.ID)
	}
	if cfg.Name != "P vs NP Proofs" {
		t.Fatalf("cfg.Name = %q, want P vs NP Proofs", cfg.Name)
	}
	if cfg.RepoURL != "https://github.com/open-goat/pequalnp-proofs" {
		t.Fatalf("cfg.RepoURL = %q, want open-goat/pequalnp-proofs", cfg.RepoURL)
	}
	if cfg.SiteURL != "https://pequalnp.treedb.dev" {
		t.Fatalf("cfg.SiteURL = %q, want https://pequalnp.treedb.dev", cfg.SiteURL)
	}
	if cfg.ManifestURL != "https://pequalnp.treedb.dev/release/manifest.json" {
		t.Fatalf("cfg.ManifestURL = %q, want https://pequalnp.treedb.dev/release/manifest.json", cfg.ManifestURL)
	}
	if len(cfg.Facets) < 4 {
		t.Fatalf("expected >=4 facets, got %d", len(cfg.Facets))
	}
}

func TestLoadSearchConfigResolvesRelativeManifestURL(t *testing.T) {
	cases := []struct {
		name     string
		site     string
		manifest string
		want     string
	}{
		{
			name:     "root site with dot-relative manifest",
			site:     "https://pequalnp.treedb.dev",
			manifest: "./release/manifest.json",
			want:     "https://pequalnp.treedb.dev/release/manifest.json",
		},
		{
			name:     "subdirectory site without trailing slash",
			site:     "https://example.org/pequalnp",
			manifest: "./release/manifest.json",
			want:     "https://example.org/pequalnp/release/manifest.json",
		},
		{
			name:     "subdirectory site with trailing slash",
			site:     "https://example.org/pequalnp/",
			manifest: "./release/manifest.json",
			want:     "https://example.org/pequalnp/release/manifest.json",
		},
		{
			name:     "subdirectory site with root-relative manifest",
			site:     "https://example.org/pequalnp/",
			manifest: "/release/manifest.json",
			want:     "https://example.org/release/manifest.json",
		},
		{
			name:     "absolute manifest URL preserved",
			site:     "https://example.org/pequalnp/",
			manifest: "https://cdn.example.org/manifest.json",
			want:     "https://cdn.example.org/manifest.json",
		},
	}

	tmpDir := t.TempDir()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{
				"schemaVersion": 1,
				"id":            "pequalnp-index",
				"branding":      map[string]any{"title": "Test Index", "shortName": "Test"},
				"urls": map[string]any{
					"site":     tc.site,
					"manifest": tc.manifest,
				},
			})
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			cfgPath := filepath.Join(tmpDir, "search.config.json")
			if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}
			cfg, err := LoadSearchConfig(cfgPath)
			if err != nil {
				t.Fatalf("LoadSearchConfig: %v", err)
			}
			if cfg.ManifestURL != tc.want {
				t.Fatalf("cfg.ManifestURL = %q, want %q", cfg.ManifestURL, tc.want)
			}
		})
	}
}

func TestPequalNPFixtureLoadsThroughObjSearch(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "..", "web", "search.config.json")
	cfg, err := LoadSearchConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadSearchConfig: %v", err)
	}

	// Fixture mirroring open-goat/pequalnp-proofs tracks + notes/*.md.
	records := []DeclRecord{
		{ID: 1, Name: "CircuitLowerBounds.not_gate_bound", Short: "not_gate_bound", Kind: "theorem", Area: "CircuitLowerBounds", Module: "CircuitLowerBounds.Basic", File: "CircuitLowerBounds/Basic.lean", Line: 12, Sig: "theorem not_gate_bound : True", Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 2, Name: "Defs.Circuit", Short: "Circuit", Kind: "structure", Area: "Defs", Module: "Defs.Circuit", File: "Defs/Circuit.lean", Line: 5, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 3, Name: "Gct.obstruction", Short: "obstruction", Kind: "lemma", Area: "Gct", Module: "Gct.Basic", File: "Gct/Basic.lean", Line: 21, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 4, Name: "Library.util", Short: "util", Kind: "def", Area: "Library", Module: "Library.Util", File: "Library/Util.lean", Line: 3, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 5, Name: "MetaComplexity.mcsp_hard", Short: "mcsp_hard", Kind: "theorem", Area: "MetaComplexity", Module: "MetaComplexity.MCSP", File: "MetaComplexity/MCSP.lean", Line: 44, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 6, Name: "Outside.bridge", Short: "bridge", Kind: "lemma", Area: "Outside", Module: "Outside.Bridge", File: "Outside/Bridge.lean", Line: 9, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 7, Name: "ProofComplexity.resolution_lb", Short: "resolution_lb", Kind: "theorem", Area: "ProofComplexity", Module: "ProofComplexity.Resolution", File: "ProofComplexity/Resolution.lean", Line: 30, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 8, Name: "Search.earmark", Short: "earmark", Kind: "theorem", Area: "Search", Module: "Search.Earmark", File: "Search/Earmark.lean", Line: 18, Lab: "Lean Proofs", Repo: "open-goat/pequalnp-proofs"},
		{ID: 9, Name: "notes.overview", Short: "overview.md", Kind: "note", Area: "Notes", Module: "notes/overview.md", File: "notes/overview.md", Line: 1, Doc: "Research note on proof tracks", Lab: "Notes", Repo: "open-goat/pequalnp-proofs"},
	}

	var buf strings.Builder
	for _, r := range records {
		doc := DeclToDocument(r)
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("marshal doc %q: %v", r.Name, err)
		}
		buf.Write(raw)
		buf.WriteByte('\n')
	}

	adapter := objsearch.NewJSONLAdapter(cfg.RepoURL + "/blob/main/{id}")
	docs, err := adapter.LoadReader(context.Background(), strings.NewReader(buf.String()))
	if err != nil {
		t.Fatalf("JSONLAdapter.LoadReader: %v", err)
	}
	if len(docs) != len(records) {
		t.Fatalf("got %d docs, want %d", len(docs), len(records))
	}

	areas := make(map[string]bool)
	hasNote := false
	for _, d := range docs {
		if d.URL == "" {
			t.Fatalf("expected URL to be rendered for doc %q", d.ID)
		}
		for _, a := range d.Facets["area"] {
			areas[a] = true
		}
		if d.Kind == "note" {
			hasNote = true
		}
	}
	for _, track := range []string{"CircuitLowerBounds", "Defs", "Gct", "Library", "MetaComplexity", "Outside", "ProofComplexity", "Search"} {
		if !areas[track] {
			t.Fatalf("missing expected track %q in loaded objsearch documents", track)
		}
	}
	if !hasNote {
		t.Fatal("expected notes/*.md document with kind=note")
	}
}
