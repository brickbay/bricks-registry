package registry

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	spec "github.com/brickbay/bricks-spec"
)

type RepoConfig struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Ref  string `json:"ref"`
}

type Config struct {
	Repos []RepoConfig `json:"repos"`
}

func ReadConfig(configPath string) (Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", configPath, err)
	}
	return config, nil
}

func SerializeCatalog(catalog spec.Catalog) ([]byte, error) {
	data, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	"coverage":     true,
}

func findBricks(repoDir string) ([]string, error) {
	var found []string
	err := filepath.WalkDir(repoDir, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if current == repoDir {
				return nil
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") || skipDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() == "brick.json" {
			relative, err := filepath.Rel(repoDir, current)
			if err != nil {
				return err
			}
			found = append(found, filepath.ToSlash(relative))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(found)
	return found, nil
}

// BuildCatalog scans each configured repo under root, validates every brick
// directory with bricks-spec, and returns the deterministic catalog.
func BuildCatalog(config Config, root string) (spec.Catalog, error) {
	var errors []string
	sources := make([]spec.CatalogSource, 0, len(config.Repos))
	bricks := make([]spec.CatalogBrick, 0)
	seen := make(map[string]string)

	for _, repo := range config.Repos {
		repoDir := filepath.Join(root, repo.Name)
		info, err := os.Stat(repoDir)
		if err != nil || !info.IsDir() {
			errors = append(errors, fmt.Sprintf("%s: source checkout not found at %s", repo.Name, repoDir))
			continue
		}

		manifests, err := findBricks(repoDir)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: scan failed: %v", repo.Name, err))
			continue
		}

		for _, manifestRel := range manifests {
			brickDir := filepath.Dir(filepath.Join(repoDir, filepath.FromSlash(manifestRel)))
			result := spec.ValidateBrickDir(brickDir)
			if len(result.Errors) > 0 {
				for _, message := range result.Errors {
					errors = append(errors, fmt.Sprintf("%s/%s: %s", repo.Name, manifestRel, message))
				}
				continue
			}

			id := repo.Name + "/" + result.Manifest.Name
			if first, ok := seen[id]; ok {
				errors = append(errors, fmt.Sprintf("%s/%s: duplicate brick id %s (also %s)", repo.Name, manifestRel, id, first))
				continue
			}
			seen[id] = manifestRel

			brickDirRel := path.Dir(manifestRel)
			bricks = append(bricks, spec.CatalogBrick{
				ID:           id,
				Repo:         repo.Name,
				Path:         brickDirRel,
				ManifestPath: manifestRel,
				Readme:       path.Join(brickDirRel, "README.md"),
				Manifest:     *result.Manifest,
			})
		}

		sources = append(sources, spec.CatalogSource{Repo: repo.Name, URL: repo.URL, Ref: repo.Ref})
	}

	if len(errors) > 0 {
		return spec.Catalog{}, fmt.Errorf("catalog generation failed:\n  %s", strings.Join(errors, "\n  "))
	}

	sort.Slice(bricks, func(i, j int) bool {
		return bricks[i].ID < bricks[j].ID
	})

	catalog := spec.Catalog{
		CatalogVersion: 1,
		Sources:        sources,
		Bricks:         bricks,
	}

	if schemaErrors := spec.ValidateCatalog(&catalog); len(schemaErrors) > 0 {
		return spec.Catalog{}, fmt.Errorf("generated catalog does not conform to bricks-spec:\n  %s", strings.Join(schemaErrors, "\n  "))
	}

	return catalog, nil
}
