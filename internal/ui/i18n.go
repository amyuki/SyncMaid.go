package ui

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"syncmaid/internal/atomicfile"
)

// Catalog manages embedded 4-language UI catalogs and persisted Data/locale selection.
type Catalog struct {
	tables   map[string]map[string]string
	tag      string
	resolved string
	dataDir  string
}

// LoadCatalog parses embedded locales/*.json and resolves the stored or system locale.
func LoadCatalog(fsys embed.FS, dataDir string, sysLocale string) (*Catalog, error) {
	c := &Catalog{
		tables:  map[string]map[string]string{},
		dataDir: dataDir,
	}
	for _, lang := range []string{"en", "ja", "zh-Hans", "zh-Hant"} {
		b, err := fs.ReadFile(fsys, "locales/"+lang+".json")
		if err != nil {
			continue
		}
		var tbl map[string]string
		if err := json.Unmarshal(b, &tbl); err == nil {
			c.tables[lang] = tbl
		}
	}

	if dataDir != "" {
		if ver, err := atomicfile.ReadRegular(filepath.Join(dataDir, "locale"), 128); err == nil && ver.Info != nil {
			c.tag = strings.TrimSpace(string(ver.Data))
		}
	}
	c.resolved = resolveLocaleTag(c.tag, sysLocale)
	return c, nil
}

// Tag returns the configured locale tag ("" for system default).
func (c *Catalog) Tag() string {
	if c == nil {
		return ""
	}
	return c.tag
}

// Resolved returns the active concrete locale tag ("en", "ja", "zh-Hans", "zh-Hant").
func (c *Catalog) Resolved() string {
	if c == nil || c.resolved == "" {
		return "zh-Hans"
	}
	return c.resolved
}

// SetLocale persists tag to Data/locale (using atomicfile) and updates the resolved language.
func (c *Catalog) SetLocale(tag string, sysLocale string) error {
	if c == nil {
		return errors.New("catalog unavailable")
	}
	norm := normalizeLocaleTag(tag)
	if tag != "" && norm == "" {
		return errors.New("unsupported locale tag")
	}
	if c.dataDir != "" {
		if _, err := atomicfile.Publish(filepath.Join(c.dataDir, "locale"), []byte(norm), ".syncmaid-locale-*.tmp", nil); err != nil {
			return err
		}
	}
	c.tag = norm
	c.resolved = resolveLocaleTag(norm, sysLocale)
	return nil
}

// Lookup translates a catalog key, falling back to English then the raw key.
func (c *Catalog) Lookup(key string) string {
	if c == nil || key == "" {
		return key
	}
	if tbl := c.tables[c.resolved]; tbl != nil {
		if v, ok := tbl[key]; ok && v != "" {
			return v
		}
	}
	if c.resolved != "zh-Hans" {
		if tbl := c.tables["en"]; tbl != nil {
			if v, ok := tbl[key]; ok && v != "" {
				return v
			}
		}
	}
	return key
}

func resolveLocaleTag(tag, sysLocale string) string {
	if r := normalizeLocaleTag(tag); r != "" {
		return r
	}
	if r := normalizeLocaleTag(sysLocale); r != "" {
		return r
	}
	return "zh-Hans"
}

func normalizeLocaleTag(tag string) string {
	low := strings.ToLower(strings.TrimSpace(tag))
	switch {
	case low == "":
		return ""
	case strings.HasPrefix(low, "en"):
		return "en"
	case strings.HasPrefix(low, "ja"):
		return "ja"
	case strings.Contains(low, "hant") || strings.Contains(low, "tw") || strings.Contains(low, "hk") || strings.Contains(low, "mo"):
		return "zh-Hant"
	case strings.HasPrefix(low, "zh"):
		return "zh-Hans"
	default:
		return ""
	}
}
