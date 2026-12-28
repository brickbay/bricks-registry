package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"site/index.html":      "<!doctype html>",
		"site/assets/app.js":   "console.log('app');",
		"site/assets/site.css": "body{}",
		"catalog.json":         `{"catalog_version":1,"sources":[],"bricks":[]}`,
		"assets/logo.svg":      "<svg></svg>",
	}
	for name, content := range files {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestBuildSiteCopiesFiles(t *testing.T) {
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "_site")
	if err := buildSite(root, out); err != nil {
		t.Fatalf("buildSite: %v", err)
	}
	for _, name := range []string{"index.html", "assets/app.js", "assets/site.css", "assets/logo.svg", "catalog.json"} {
		data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("missing output %s: %v", name, err)
		}
		if len(data) == 0 {
			t.Fatalf("output %s is empty", name)
		}
	}
}

func TestBuildSiteRejectsUnsafeOutput(t *testing.T) {
	root := fixture(t)
	for _, out := range []string{root, filepath.Dir(root)} {
		if err := buildSite(root, out); err == nil {
			t.Fatalf("expected buildSite to reject %s", out)
		}
	}
}

func TestBuildSiteRequiresSiteAndCatalog(t *testing.T) {
	root := fixture(t)
	if err := os.Remove(filepath.Join(root, "catalog.json")); err != nil {
		t.Fatal(err)
	}
	if err := buildSite(root, filepath.Join(t.TempDir(), "out")); err == nil {
		t.Fatal("expected buildSite to fail without catalog.json")
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run --help exited %d", code)
	}
	if !strings.Contains(stdout.String(), "usage: site") {
		t.Fatalf("unexpected help output: %q", stdout.String())
	}
}
