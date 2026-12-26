package zas

import (
	"os"
	"path/filepath"
	"testing"
)

// Init.Run must return an error instead of panicking on a write failure.

func TestInitRunWriteFailureReturnsError(t *testing.T) {
	t.Chdir(t.TempDir())
	// Make Dir a regular file so it cannot hold the scaffold files.
	if err := os.WriteFile(Dir, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	i := &Init{}
	if err := i.Run(); err == nil {
		t.Fatal("Init.Run(): want error, got nil")
	}
}

func TestInitRunOK(t *testing.T) {
	t.Chdir(t.TempDir())
	i := &Init{}
	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}
	if _, err := os.Stat(filepath.Join(Dir, "config.yml")); err != nil {
		t.Fatalf("config.yml not written: %v", err)
	}
}

// Init.Run must scaffold a layout.html alongside config.yml, so that the
// documented "zas init && zas" quickstart succeeds without a manual step.
func TestInitRunScaffoldsLayout(t *testing.T) {
	t.Chdir(t.TempDir())
	i := &Init{}
	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}
	if _, err := os.Stat(LayoutFile); err != nil {
		t.Fatalf("layout.html not written: %v", err)
	}
}

// Without Force, Init.Run must not overwrite an existing config.yml: a
// second "zas init" must never silently discard hand-edited configuration.
func TestInitRunWithoutForceLeavesExistingConfigUntouched(t *testing.T) {
	t.Chdir(t.TempDir())
	i := &Init{}
	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}

	custom := []byte("zas:\n  layout: custom.html\nsite:\n  baseurl: https://example.org\n")
	if err := os.WriteFile(ConfigFile, custom, DefaultFilePerm); err != nil {
		t.Fatal(err)
	}

	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}

	got, err := os.ReadFile(ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(custom) {
		t.Fatalf("config.yml was overwritten without -force: got %q, want %q", got, custom)
	}
}

// Without Force, Init.Run must likewise leave an existing layout.html
// untouched.
func TestInitRunWithoutForceLeavesExistingLayoutUntouched(t *testing.T) {
	t.Chdir(t.TempDir())
	i := &Init{}
	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}

	custom := []byte("<html><body>custom layout {{.Body}}</body></html>")
	if err := os.WriteFile(LayoutFile, custom, DefaultFilePerm); err != nil {
		t.Fatal(err)
	}

	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}

	got, err := os.ReadFile(LayoutFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(custom) {
		t.Fatalf("layout.html was overwritten without -force: got %q, want %q", got, custom)
	}
}

// With Force set, Init.Run must overwrite an existing config.yml and
// layout.html with the scaffolded defaults.
func TestInitRunWithForceOverwritesExisting(t *testing.T) {
	t.Chdir(t.TempDir())
	i := &Init{}
	if err := i.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}

	if err := os.WriteFile(ConfigFile, []byte("stale config"), DefaultFilePerm); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(LayoutFile, []byte("stale layout"), DefaultFilePerm); err != nil {
		t.Fatal(err)
	}

	forced := &Init{Force: true}
	if err := forced.Run(); err != nil {
		t.Fatalf("Init.Run() error = %v, want nil", err)
	}

	gotConfig, err := os.ReadFile(ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotConfig) == "stale config" {
		t.Fatal("config.yml was not overwritten with -force")
	}

	gotLayout, err := os.ReadFile(LayoutFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotLayout) == "stale layout" {
		t.Fatal("layout.html was not overwritten with -force")
	}
}

func TestInitRunRejectsLinkedScaffoldDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	outside := t.TempDir()
	if err := os.Symlink(outside, Dir); err != nil {
		t.Fatal(err)
	}

	for _, force := range []bool{false, true} {
		if err := (&Init{Force: force}).Run(); err == nil {
			t.Errorf("Init.Run() with Force=%t accepted a linked .zas directory", force)
		}
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatal("Init.Run() created files outside the site")
	}
}

func TestInitRunPreservesScaffoldLinkTargets(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir(Dir, DefaultDirPerm); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	missing := filepath.Join(outside, "missing")
	existing := filepath.Join(outside, "existing")
	const original = "original content"
	if err := os.WriteFile(existing, []byte(original), DefaultFilePerm); err != nil {
		t.Fatal(err)
	}
	for path, target := range map[string]string{ConfigFile: missing, LayoutFile: existing} {
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
	}

	for _, force := range []bool{false, true} {
		if err := (&Init{Force: force}).Run(); err != nil {
			t.Fatalf("Init.Run() with Force=%t: %v", force, err)
		}
		for _, path := range []string{ConfigFile, LayoutFile} {
			info, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if force && !info.Mode().IsRegular() || !force && info.Mode()&os.ModeSymlink == 0 {
				t.Errorf("%s with Force=%t has mode %v", path, force, info.Mode())
			}
		}
		if _, err := os.Lstat(missing); !os.IsNotExist(err) {
			t.Errorf("Init.Run() with Force=%t: missing target stat = %v, want not exist", force, err)
		}
		if got, err := os.ReadFile(existing); err != nil || string(got) != original {
			t.Errorf("Init.Run() with Force=%t: existing target = %q, %v", force, got, err)
		}
	}
}
