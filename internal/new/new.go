package new

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Env struct {
	Name    string
	Version string
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
}

//go:embed all:template
var templateFS embed.FS

//go:embed all:definitions
var definitionsFS embed.FS

func New(env Env, projectName string) error {
	if projectName == "" {
		return errors.New("project name cannot be empty")
	}

	version := strings.TrimPrefix(env.Version, "v")
	if version == "" || version == "." || version == ".." || filepath.Base(version) != version {
		return fmt.Errorf("invalid Ceilo version %q", env.Version)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	projectDir := projectName
	info, err := os.Stat(projectDir)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(projectDir, 0o755); err != nil {
			return err
		}
		info, err = os.Stat(projectDir)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("project path %q is not a directory", projectName)
	}

	entries, err := os.ReadDir(projectDir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		names := make(map[string]bool, len(entries))
		for _, entry := range entries {
			names[entry.Name()] = true
		}

		if names["rokit.toml"] && names["ember.toml"] {
			return fmt.Errorf("project directory %q cannot contain both rokit.toml and ember.toml", projectName)
		}

		isRokitProject := len(entries) == 1 && names["rokit.toml"]
		isEmberProject := len(entries) == 3 &&
			names["ember.toml"] && names["ember.lock"] && names[".gitignore"]
		if !isRokitProject && !isEmberProject {
			return fmt.Errorf("project directory %q is not empty", projectName)
		}
	}

	templateSubFS, err := fs.Sub(templateFS, "template")
	if err != nil {
		return err
	}
	if err := os.CopyFS(projectDir, templateSubFS); err != nil {
		return err
	}

	luaurcPath := filepath.Join(projectDir, ".ceilo", ".luaurc")
	luaurc, err := os.ReadFile(luaurcPath)
	if err != nil {
		return err
	}
	luaurc = []byte(strings.ReplaceAll(string(luaurc), "@VERSION@", version))
	if err := os.WriteFile(luaurcPath, luaurc, 0o644); err != nil {
		return err
	}

	fmt.Printf("Project \"%s\" is created.\n", projectDir)

	definitionSubFS, err := fs.Sub(definitionsFS, "definitions/.ceilo/typedefs")
	if err != nil {
		return err
	}

	ceiloDir := filepath.Join(homeDir, ".ceilo")
	versionDir := filepath.Join(ceiloDir, version)
	if err := os.MkdirAll(ceiloDir, 0o755); err != nil {
		return err
	}
	if err := os.RemoveAll(versionDir); err != nil {
		return err
	}
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		return err
	}
	return os.CopyFS(filepath.Join(versionDir, "typedefs"), definitionSubFS)
}
