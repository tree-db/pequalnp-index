package searchdb

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/snissn/pequalnp-index/tools/internal/leanparse"
	"github.com/snissn/pequalnp-index/tools/internal/objsearch"
)

// DefaultSearchConfig returns the built-in objsearch.SearchConfig metadata for
// the pequalnp-index corpus (open-goat/pequalnp-proofs).
func DefaultSearchConfig() objsearch.SearchConfig {
	return objsearch.SearchConfig{
		ID:          "pequalnp-index",
		Name:        "P vs NP Proofs",
		Description: "Instant zero-server search across machine-checked Lean 4 complexity-theory proofs from open-goat/pequalnp-proofs (pequalnp.com), powered by TreeDB WASM + OPFS.",
		SiteURL:     "https://pequalnp.treedb.dev",
		RepoURL:     "https://github.com/open-goat/pequalnp-proofs",
		ManifestURL: "https://pequalnp.treedb.dev/release/manifest.json",
		Facets: []objsearch.FacetDef{
			{ID: "area", Label: "Mathematical areas"},
			{ID: "kind", Label: "Declaration kind"},
			{ID: "lab", Label: "Content type"},
			{ID: "sort", Label: "Sort order"},
		},
		Tabs: []objsearch.TabDef{
			{ID: "areas", Label: "Proof Tracks"},
			{ID: "search", Label: "Search Declarations"},
		},
	}
}

type webSearchConfig struct {
	SchemaVersion int               `json:"schemaVersion"`
	ID            string            `json:"id"`
	StoreName     string            `json:"storeName"`
	Branding      *webBranding      `json:"branding"`
	URLs          *webURLs          `json:"urls"`
	Facets        map[string]string `json:"facets"`
	Tabs          map[string]string `json:"tabs"`
	EmptyState    *webEmptyState    `json:"emptyState"`
	Plugins       []string          `json:"plugins"`
	Plugin        string            `json:"plugin"`
}

type webBranding struct {
	Title       string `json:"title"`
	ShortName   string `json:"shortName"`
	AriaLabel   string `json:"ariaLabel"`
	PoweredBy   string `json:"poweredBy"`
	Description string `json:"description"`
}

type webURLs struct {
	Site       string `json:"site"`
	Parent     string `json:"parent"`
	Repo       string `json:"repo"`
	ReleaseTag string `json:"releaseTag"`
	ReleaseApi string `json:"releaseApi"`
	Manifest   string `json:"manifest"`
	Skill      string `json:"skill"`
}

type webEmptyState struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ActionLabel string `json:"actionLabel"`
}

// LoadSearchConfig loads and validates a SearchConfig through objsearch.
// It accepts both canonical objsearch.SearchConfig JSON and the web UI's
// search.config.json envelope format (converting it to objsearch.SearchConfig).
func LoadSearchConfig(path string) (objsearch.SearchConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return objsearch.SearchConfig{}, fmt.Errorf("read search config %q: %w", path, err)
	}
	if cfg, err := objsearch.ParseConfig(data); err == nil {
		return cfg, nil
	} else {
		var w webSearchConfig
		if jErr := json.Unmarshal(data, &w); jErr != nil {
			return objsearch.SearchConfig{}, fmt.Errorf("parse search config %q: %w", path, err)
		}
		if w.SchemaVersion == 0 && w.Branding == nil && w.URLs == nil && w.StoreName == "" && len(w.Plugins) == 0 && w.Plugin == "" {
			return objsearch.SearchConfig{}, fmt.Errorf("parse search config %q: %w", path, err)
		}
		cfg := w.toObjSearchConfig()
		if vErr := cfg.Validate(); vErr != nil {
			return objsearch.SearchConfig{}, fmt.Errorf("validate search config %q: %w", path, vErr)
		}
		return cfg, nil
	}
}

func (w webSearchConfig) toObjSearchConfig() objsearch.SearchConfig {
	cfg := objsearch.SearchConfig{ID: w.ID}
	if w.Branding != nil {
		cfg.Name = strings.TrimSpace(w.Branding.ShortName)
		if cfg.Name == "" {
			cfg.Name = strings.TrimSpace(w.Branding.Title)
		}
		cfg.Description = w.Branding.Description
	}
	if w.URLs != nil {
		if isAbsHTTPURL(w.URLs.Site) {
			cfg.SiteURL = w.URLs.Site
		}
		if isAbsHTTPURL(w.URLs.Repo) {
			cfg.RepoURL = w.URLs.Repo
		}
		if resolved := resolveManifestURL(w.URLs.Manifest, cfg.SiteURL); resolved != "" {
			cfg.ManifestURL = resolved
		}
	}
	if len(w.Facets) > 0 {
		keys := make([]string, 0, len(w.Facets))
		for k := range w.Facets {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		cfg.Facets = make([]objsearch.FacetDef, 0, len(keys))
		for _, k := range keys {
			cfg.Facets = append(cfg.Facets, objsearch.FacetDef{
				ID:    camelToSnake(k),
				Label: w.Facets[k],
			})
		}
	}
	if len(w.Tabs) > 0 {
		keys := make([]string, 0, len(w.Tabs))
		for k := range w.Tabs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		cfg.Tabs = make([]objsearch.TabDef, 0, len(keys))
		for _, k := range keys {
			cfg.Tabs = append(cfg.Tabs, objsearch.TabDef{
				ID:    camelToSnake(k),
				Label: w.Tabs[k],
			})
		}
	}
	return cfg
}

func resolveManifestURL(rawManifest, siteURL string) string {
	rawManifest = strings.TrimSpace(rawManifest)
	if rawManifest == "" {
		return ""
	}
	if isAbsHTTPURL(rawManifest) {
		return rawManifest
	}
	if !isAbsHTTPURL(siteURL) {
		return ""
	}
	base, err := url.Parse(siteURL)
	if err != nil {
		return ""
	}
	ref, err := url.Parse(rawManifest)
	if err != nil {
		return ""
	}
	if base.Path != "" && !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	resolved := base.ResolveReference(ref).String()
	if !isAbsHTTPURL(resolved) {
		return ""
	}
	return resolved
}

func isAbsHTTPURL(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func camelToSnake(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= 'A' && ch <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteByte(ch + ('a' - 'A'))
		} else {
			b.WriteByte(ch)
		}
	}
	return b.String()
}

// DeclToDocument adapts a Lean 4 / note DeclRecord (including leanparse.Ref
// literature citations) into a generic objsearch.Document. This is the single
// domain adapter seam between searchdb and objsearch.
func DeclToDocument(d DeclRecord) objsearch.Document {
	id := d.Name
	if d.ID > 0 {
		id = strconv.FormatUint(uint64(d.ID), 10)
	}
	title := d.Short
	if title == "" {
		title = d.Name
	}

	facets := make(map[string][]string)
	if d.Lab != "" {
		facets["lab"] = []string{d.Lab}
	}
	if d.Repo != "" {
		facets["repo"] = []string{d.Repo}
	}
	if d.Area != "" {
		facets["area"] = []string{d.Area}
	}
	if d.Subarea != "" {
		facets["subarea"] = []string{d.Subarea}
	}
	if d.Kind != "" {
		facets["kind"] = []string{d.Kind}
	}

	var links []string
	var author string
	for _, ref := range d.Refs {
		if ref.URL != "" {
			links = append(links, ref.URL)
		}
		if ref.Authors != "" && author == "" {
			author = ref.Authors
		}
	}

	extra := map[string]any{
		"name":   d.Name,
		"module": d.Module,
		"file":   d.File,
		"line":   d.Line,
	}
	if d.Mega {
		extra["mega"] = true
	}
	if len(d.Refs) > 0 {
		refsCopy := make([]leanparse.Ref, len(d.Refs))
		copy(refsCopy, d.Refs)
		extra["refs"] = refsCopy
	}

	return objsearch.Document{
		ID:      id,
		Title:   title,
		Kind:    d.Kind,
		Summary: d.Doc,
		Body:    d.Sig,
		URL:     d.URL,
		Author:  author,
		Source:  d.Repo,
		Facets:  facets,
		Links:   links,
		Extra:   extra,
	}
}
