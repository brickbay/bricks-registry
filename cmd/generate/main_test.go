package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixtureBrick(t *testing.T, repoDir, brickPath, name string) {
	t.Helper()
	dir := filepath.Join(repoDir, filepath.FromSlash(brickPath))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := map[string]any{
		"name":        name,
		"type":        "brick",
		"language":    "go",
		"kind":        "linked",
		"port":        nil,
		"concurrency": "safe",
		"capabilities": map[string]any{
			"offline":       true,
			"network":       false,
			"durable":       false,
			"single-writer": false,
			"needs-admin":   false,
		},
		"module":        "github.com/brickbay/bricks-test",
		"package":       "github.com/brickbay/bricks-test/pkg/" + name,
		"spec":          "1.x",
		"when_to_use":   "Test brick.",
		"failure_modes": []string{"returns an error on invalid input"},
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "brick.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# "+name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunHelpAndBadArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Errorf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "usage: generate") {
		t.Errorf("expected usage, got %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"--nope"}, &stdout, &stderr); code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRunGenerateThenCheck(t *testing.T) {
	root := t.TempDir()
	repoDir := filepath.Join(root, "bricks-test")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixtureBrick(t, repoDir, "pkg/alpha", "alpha")

	configPath := filepath.Join(root, "registry.config.json")
	config := map[string]any{
		"repos": []map[string]any{
			{"name": "bricks-test", "url": "https://github.com/brickbay/bricks-test", "ref": "main"},
		},
	}
	configData, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(root, "catalog.json")
	baseArgs := []string{"--root", root, "--out", outPath, "--config", configPath}

	var stdout, stderr bytes.Buffer
	if code := run(baseArgs, &stdout, &stderr); code != 0 {
		t.Fatalf("generate failed with %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var catalog map[string]any
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	bricks := catalog["bricks"].([]any)
	if len(bricks) != 1 || bricks[0].(map[string]any)["id"] != "bricks-test/alpha" {
		t.Fatalf("unexpected catalog: %s", data)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(append(baseArgs, "--check"), &stdout, &stderr); code != 0 {
		t.Fatalf("expected up-to-date check to pass, got %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "is up to date") {
		t.Errorf("expected up-to-date message, got %q", stdout.String())
	}

	writeFixtureBrick(t, repoDir, "pkg/beta", "beta")
	stdout.Reset()
	stderr.Reset()
	if code := run(append(baseArgs, "--check"), &stdout, &stderr); code != 1 {
		t.Errorf("expected stale check to fail, got %d", code)
	}
	if !strings.Contains(stderr.String(), "out of date") {
		t.Errorf("expected out-of-date message, got %q", stderr.String())
	}
}
