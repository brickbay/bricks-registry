package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/brickbay/bricks-registry/internal/registry"
)

func usage() string {
	return strings.Join([]string{
		"usage: generate [options]",
		"",
		"Options:",
		"  --root <dir>    Directory containing source repo checkouts (default: parent of this repo)",
		"  --remote        Clone each configured repo at its ref into a temp dir instead of using --root",
		"  --out <file>    Catalog output path (default: catalog.json in this repo)",
		"  --config <file> Source config path (default: registry.config.json in this repo)",
		"  --check         Fail if the existing catalog file differs from generated output",
	}, "\n")
}

type options struct {
	root   string
	out    string
	config string
	remote bool
	check  bool
	help   bool
}

func parseArgs(args []string) (options, error) {
	var opts options
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch arg {
		case "--remote":
			opts.remote = true
		case "--check":
			opts.check = true
		case "--help", "-h":
			opts.help = true
		case "--root", "--out", "--config":
			if index+1 >= len(args) {
				return options{}, fmt.Errorf("%s requires a value", arg)
			}
			value, err := filepath.Abs(args[index+1])
			if err != nil {
				return options{}, err
			}
			index++
			switch arg {
			case "--root":
				opts.root = value
			case "--out":
				opts.out = value
			case "--config":
				opts.config = value
			}
		default:
			return options{}, fmt.Errorf("unknown argument: %s", arg)
		}
	}
	return opts, nil
}

func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		wd, err := os.Getwd()
		if err != nil {
			return "."
		}
		return wd
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

func cloneSources(config registry.Config) (string, error) {
	tempRoot, err := os.MkdirTemp("", "bricks-registry-")
	if err != nil {
		return "", err
	}
	for _, repo := range config.Repos {
		target := filepath.Join(tempRoot, repo.Name)
		command := exec.Command("git", "clone", "--depth", "1", "--branch", repo.Ref, "--quiet", repo.URL, target)
		output, err := command.CombinedOutput()
		if err != nil {
			os.RemoveAll(tempRoot)
			return "", fmt.Errorf("failed to clone %s at %s: %v: %s", repo.URL, repo.Ref, err, strings.TrimSpace(string(output)))
		}
	}
	return tempRoot, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usage())
		return 2
	}
	if opts.help {
		fmt.Fprintln(stdout, usage())
		return 0
	}

	root := repoRoot()
	configPath := opts.config
	if configPath == "" {
		configPath = filepath.Join(root, "registry.config.json")
	}
	outPath := opts.out
	if outPath == "" {
		outPath = filepath.Join(root, "catalog.json")
	}

	config, err := registry.ReadConfig(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	sourceRoot := opts.root
	var tempRoot string
	if opts.remote {
		tempRoot, err = cloneSources(config)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer os.RemoveAll(tempRoot)
		sourceRoot = tempRoot
	} else if sourceRoot == "" {
		sourceRoot = filepath.Dir(root)
	}

	catalog, err := registry.BuildCatalog(config, sourceRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	serialized, err := registry.SerializeCatalog(catalog)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	if opts.check {
		existing, err := os.ReadFile(outPath)
		if err != nil {
			fmt.Fprintf(stderr, "%s does not exist; run make generate\n", outPath)
			return 1
		}
		if string(existing) != string(serialized) {
			fmt.Fprintf(stderr, "%s is out of date; run make generate\n", outPath)
			return 1
		}
		fmt.Fprintf(stdout, "%s is up to date (%d bricks)\n", outPath, len(catalog.Bricks))
		return 0
	}

	if err := os.WriteFile(outPath, serialized, 0o644); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s: %d bricks from %d sources\n", outPath, len(catalog.Bricks), len(catalog.Sources))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
