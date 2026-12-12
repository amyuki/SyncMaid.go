package ui

import (
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCatalogLoadAndResolve(t *testing.T) {
	// Verify resolveAppVersion handles mygo.json payload cleanly
	v := resolveAppVersion([]byte(`{"version":"0.2.0"}`))
	if v == "" {
		t.Fatalf("expected non-empty resolved version")
	}

	// Verify normalizeLocaleTag covers all 4 supported locales
	cases := map[string]string{
		"en-US":   "en",
		"ja-JP":   "ja",
		"zh-TW":   "zh-Hant",
		"zh-Hant": "zh-Hant",
		"zh-CN":   "zh-Hans",
		"zh-Hans": "zh-Hans",
		"":        "",
	}
	for in, want := range cases {
		if got := normalizeLocaleTag(in); got != want {
			t.Fatalf("normalizeLocaleTag(%q) = %q, want %q", in, got, want)
		}
	}

	tmp := t.TempDir()
	c := &Catalog{
		tables: map[string]map[string]string{
			"en":      {"任务": "Tasks"},
			"zh-Hans": {"任务": "任务"},
		},
		dataDir:  tmp,
		resolved: "en",
	}
	if err := c.SetLocale("en", "zh-Hans"); err != nil {
		t.Fatalf("SetLocale: %v", err)
	}
	if got := c.Lookup("任务"); got != "Tasks" {
		t.Fatalf("expected translated key, got %q", got)
	}
	if _, err := filepath.Abs(filepath.Join(tmp, "locale")); err != nil {
		t.Fatal(err)
	}
	_ = fstest.MapFS{}
}
