package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	spec "github.com/brickbay/bricks-spec"
)

func validManifest(name string) spec.Manifest {
	return spec.Manifest{
		Name:        name,
		Type:        "brick",
		Language:    "go",
		Kind:        "linked",
		Port:        nil,
		Concurrency: "safe",
		Capabilities: spec.Capabilities{
			Offline: true,
		},
		Module:       "github.com/brickbay/bricks-test",
		Package:      "github.com/brickbay/bricks-test/pkg/" + name,
		Spec:         "1.x",
		WhenToUse:    "Test brick.",
		FailureModes: []string{"returns an error on invalid input"},
	}
}

func writeBrick(t *testing.T, repoDir, brickPath string, manifest spec.Manifest, readme bool) string {
	t.Helper()
	dir := filepath.Join(repoDir, filepath.FromSlash(brickPath))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "brick.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if readme {
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# "+manifest.Name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fixtureRoot(t *testing.T) (root string, repoDir string) {
	t.Helper()
	root = t.TempDir()
	repoDir = filepath.Join(root, "bricks-test")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	return root, repoDir
}

func configFor(repos ...RepoConfig) Config {
	if len(repos) == 0 {
		return Config{}
	}
	return Config{Repos: repos}
}

func repoConfig(name string) RepoConfig {
	return RepoConfig{Name: name, URL: "https://github.com/brickbay/" + name, Ref: "main"}
}

func TestBuildCatalogDeterministicOrder(t *testing.T) {
	root, repoDir := fixtureRoot(t)
	writeBrick(t, repoDir, "pkg/zeta", validManifest("zeta"), true)
	writeBrick(t, repoDir, "pkg/alpha", validManifest("alpha"), true)

	otherRepo := filepath.Join(root, "bricks-other")
	if err := os.MkdirAll(otherRepo, 0o755); err != nil {
		t.Fatal(err)
	}
	beta := validManifest("beta")
	beta.Language = "js"
	beta.Kind = "copy-in"
	writeBrick(t, otherRepo, "bricks/beta", beta, true)

	config := configFor(repoConfig("bricks-test"), repoConfig("bricks-other"))
	catalog, err := BuildCatalog(config, root)
	if err != nil {
		t.Fatal(err)
	}

	alpha := spec.CatalogBrick{
		ID:           "bricks-test/alpha",
		Repo:         "bricks-test",
		Path:         "pkg/alpha",
		ManifestPath: "pkg/alpha/brick.json",
		Readme:       "pkg/alpha/README.md",
		Manifest:     validManifest("alpha"),
	}
	zeta := alpha
	zeta.ID = "bricks-test/zeta"
	zeta.Path = "pkg/zeta"
	zeta.ManifestPath = "pkg/zeta/brick.json"
	zeta.Readme = "pkg/zeta/README.md"
	zeta.Manifest = validManifest("zeta")
	betaBrick := spec.CatalogBrick{
		ID:           "bricks-other/beta",
		Repo:         "bricks-other",
		Path:         "bricks/beta",
		ManifestPath: "bricks/beta/brick.json",
		Readme:       "bricks/beta/README.md",
		Manifest:     beta,
	}

	expected := spec.Catalog{
		CatalogVersion: 1,
		Sources: []spec.CatalogSource{
			{Repo: "bricks-test", URL: "https://github.com/brickbay/bricks-test", Ref: "main"},
			{Repo: "bricks-other", URL: "https://github.com/brickbay/bricks-other", Ref: "main"},
		},
		Bricks: []spec.CatalogBrick{betaBrick, alpha, zeta},
	}
	if !reflect.DeepEqual(catalog, expected) {
		t.Fatalf("catalog mismatch:\n got: %#v\nwant: %#v", catalog, expected)
	}
	if errors := spec.ValidateCatalog(&catalog); len(errors) > 0 {
		t.Fatalf("catalog failed validation: %v", errors)
	}

	again, err := BuildCatalog(config, root)
	if err != nil {
		t.Fatal(err)
	}
	firstBytes, _ := SerializeCatalog(catalog)
	secondBytes, _ := SerializeCatalog(again)
	if string(firstBytes) != string(secondBytes) {
		t.Fatal("serialized catalog is not deterministic")
	}
}

func TestBuildCatalogSkipsIgnoredDirs(t *testing.T) {
	root, repoDir := fixtureRoot(t)
	writeBrick(t, repoDir, "pkg/alpha", validManifest("alpha"), true)
	writeBrick(t, repoDir, ".hidden/pkg/ghost", validManifest("ghost"), true)
	writeBrick(t, repoDir, "node_modules/pkg/ghost", validManifest("ghost"), true)
	writeBrick(t, repoDir, "vendor/pkg/ghost", validManifest("ghost"), true)

	catalog, err := BuildCatalog(configFor(repoConfig("bricks-test")), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Bricks) != 1 || catalog.Bricks[0].ID != "bricks-test/alpha" {
		t.Fatalf("unexpected bricks: %#v", catalog.Bricks)
	}
}

func TestBuildCatalogRejectsInvalidBricks(t *testing.T) {
	root, repoDir := fixtureRoot(t)
	writeBrick(t, repoDir, "pkg/alpha", validManifest("alpha"), true)

	bad := validManifest("bad")
	bad.Language = "cobol"
	writeBrick(t, repoDir, "pkg/bad", bad, true)
	writeBrick(t, repoDir, "pkg/no-readme", validManifest("no-readme"), false)
	writeBrick(t, repoDir, "pkg/renamed", validManifest("original"), true)

	_, err := BuildCatalog(configFor(repoConfig("bricks-test")), root)
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{
		`pkg/bad/brick.json: $.language`,
		`pkg/no-readme/brick.json: missing README.md`,
		`pkg/renamed/brick.json: directory name "renamed" must equal manifest name "original"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected error containing %q, got:\n%s", want, err.Error())
		}
	}
}

func TestBuildCatalogRejectsDuplicateIDs(t *testing.T) {
	root, repoDir := fixtureRoot(t)
	writeBrick(t, repoDir, "pkg/alpha", validManifest("alpha"), true)
	writeBrick(t, repoDir, "packages/alpha", validManifest("alpha"), true)

	_, err := BuildCatalog(configFor(repoConfig("bricks-test")), root)
	if err == nil || !strings.Contains(err.Error(), "duplicate brick id bricks-test/alpha") {
		t.Fatalf("expected duplicate id error, got %v", err)
	}
}

func TestBuildCatalogReportsMissingSource(t *testing.T) {
	root, _ := fixtureRoot(t)
	_, err := BuildCatalog(configFor(repoConfig("bricks-missing")), root)
	if err == nil || !strings.Contains(err.Error(), "bricks-missing: source checkout not found") {
		t.Fatalf("expected missing source error, got %v", err)
	}
}

func TestCommittedCatalogConformsToSpec(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if errors := spec.ValidateCatalogValue(raw); len(errors) > 0 {
		t.Fatalf("catalog.json failed spec validation: %v", errors)
	}
}
