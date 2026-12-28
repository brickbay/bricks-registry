package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func usage() string {
	return strings.Join([]string{
		"usage: site [options]",
		"",
		"Build the static registry site from site/ and catalog.json.",
		"",
		"Options:",
		"  --root <dir>  bricks-registry repo root (default: directory containing this command's repo)",
		"  --out <dir>   output directory (default: _site under the repo root)",
		"  --help        show this help",
	}, "\n")
}

type options struct {
	root string
	out  string
	help bool
}

func parseArgs(args []string) (options, error) {
	var opts options
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch arg {
		case "--help", "-h":
			opts.help = true
		case "--root", "--out":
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

func copyTree(source, destination string) error {
	return filepath.WalkDir(source, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, current)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(current)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
}

func copyFile(source, destination string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	return os.WriteFile(destination, data, 0o644)
}

// buildSite assembles the static site into out from the repo at root.
func buildSite(root, out string) error {
	root = filepath.Clean(root)
	out = filepath.Clean(out)
	if out == filepath.VolumeName(out)+string(filepath.Separator) {
		return fmt.Errorf("build-site: refusing to use filesystem root as output directory")
	}
	for _, protected := range []string{root, filepath.Dir(root)} {
		if out == protected || strings.HasPrefix(protected, out+string(filepath.Separator)) {
			return fmt.Errorf("build-site: refusing to use unsafe output directory %q", out)
		}
	}

	siteDir := filepath.Join(root, "site")
	if _, err := os.Stat(filepath.Join(siteDir, "index.html")); err != nil {
		return fmt.Errorf("build-site: missing site source at %s: %w", siteDir, err)
	}
	catalogPath := filepath.Join(root, "catalog.json")
	if _, err := os.Stat(catalogPath); err != nil {
		return fmt.Errorf("build-site: missing catalog at %s: %w", catalogPath, err)
	}
	logoPath := filepath.Join(root, "assets", "logo.svg")
	if _, err := os.Stat(logoPath); err != nil {
		return fmt.Errorf("build-site: missing logo at %s: %w", logoPath, err)
	}

	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := copyTree(siteDir, out); err != nil {
		return err
	}
	if err := copyFile(catalogPath, filepath.Join(out, "catalog.json")); err != nil {
		return err
	}
	if err := copyFile(logoPath, filepath.Join(out, "assets", "logo.svg")); err != nil {
		return err
	}
	return nil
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

	root := opts.root
	if root == "" {
		root = repoRoot()
	}
	out := opts.out
	if out == "" {
		out = filepath.Join(root, "_site")
	}
	if err := buildSite(root, out); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote static site to %s\n", out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
