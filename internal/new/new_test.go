package new

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewCreatesProjectAndVersionedTypedefs(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	workDir := filepath.Join(root, "work")
	if err := os.Mkdir(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previousDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	versionDir := filepath.Join(home, ".ceilo", "0.1.0")
	if err := os.MkdirAll(filepath.Join(versionDir, "typedefs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(versionDir, "old-file"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".ceilo", "other-version"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".ceilo", "other-version", "preserve"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := New(Env{Version: "v0.1.0"}, "sample"); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		filepath.Join("sample", ".vscode", "settings.json"),
		filepath.Join("sample", ".ceilo", ".luaurc"),
		filepath.Join(home, ".ceilo", "0.1.0", "typedefs", "std", "io.luau"),
		filepath.Join(home, ".ceilo", "0.1.0", "typedefs", "ceilo", "net", "client.luau"),
		filepath.Join(home, ".ceilo", "other-version", "preserve"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %q to exist: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(versionDir, "old-file")); !os.IsNotExist(err) {
		t.Errorf("old version content still exists, stat error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".ceilo", "typedefs")); !os.IsNotExist(err) {
		t.Errorf("unversioned typedefs directory exists, stat error = %v", err)
	}
	luaurc, err := os.ReadFile(filepath.Join("sample", ".ceilo", ".luaurc"))
	if err != nil {
		t.Fatal(err)
	}
	for _, alias := range []string{
		`"std": "~/.ceilo/0.1.0/typedefs/std"`,
		`"ceilo": "~/.ceilo/0.1.0/typedefs/ceilo"`,
	} {
		if !strings.Contains(string(luaurc), alias) {
			t.Errorf("generated .luaurc does not contain %q:\n%s", alias, luaurc)
		}
	}
}

func TestNewUsesCurrentDirectoryForDot(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	workDir := filepath.Join(root, "work")
	if err := os.Mkdir(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previousDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	if err := New(Env{Version: "v0.1.0"}, "."); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(workDir, ".ceilo", ".luaurc")); err != nil {
		t.Fatalf("template was not copied into the current directory: %v", err)
	}
}

func TestNewRejectsNonEmptyProjectWithoutInstallingTypedefs(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "existing.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	err := New(Env{Version: "v0.1.0"}, project)
	if err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Fatalf("New error = %v, want non-empty project error", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".ceilo")); !os.IsNotExist(err) {
		t.Errorf("typedefs were installed despite project conflict, stat error = %v", err)
	}
}

func TestNewAllowsToolchainManagerFiles(t *testing.T) {
	tests := []struct {
		name  string
		files []string
	}{
		{name: "Rokit", files: []string{"rokit.toml"}},
		{name: "Ember", files: []string{"ember.toml", "ember.lock", ".gitignore"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			home := filepath.Join(root, "home")
			project := filepath.Join(root, "project")
			if err := os.Mkdir(project, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, name := range tt.files {
				if err := os.WriteFile(filepath.Join(project, name), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)

			if err := New(Env{Version: "v0.1.0"}, project); err != nil {
				t.Fatalf("New error = %v, want toolchain-managed project to be allowed", err)
			}
			if _, err := os.Stat(filepath.Join(project, ".ceilo", ".luaurc")); err != nil {
				t.Errorf("project template was not copied: %v", err)
			}
		})
	}
}

func TestNewRejectsBothToolchainManifests(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"rokit.toml", "ember.toml", "ember.lock", ".gitignore"} {
		if err := os.WriteFile(filepath.Join(project, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	err := New(Env{Version: "v0.1.0"}, project)
	if err == nil || !strings.Contains(err.Error(), "cannot contain both") {
		t.Fatalf("New error = %v, want both manifests rejected", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".ceilo")); !os.IsNotExist(err) {
		t.Errorf("typedefs were installed despite project conflict, stat error = %v", err)
	}
}
