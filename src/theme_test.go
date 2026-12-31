//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildSystemThemeContrast(t *testing.T) {
	lightAccent := buildSystemTheme("#38bdf8", "dark", "doors")
	if lightAccent.Accent != "#38bdf8" {
		t.Fatalf("unexpected accent: %s", lightAccent.Accent)
	}
	if lightAccent.OnAccent != "#0d1117" {
		t.Fatalf("expected dark text on bright blue, got %s", lightAccent.OnAccent)
	}

	darkAccent := buildSystemTheme("#1f4e8c", "dark", "doors")
	if darkAccent.OnAccent != "#f0f6fc" {
		t.Fatalf("expected light text on dark blue, got %s", darkAccent.OnAccent)
	}
}

func TestReadDoorsAccent(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	dir := filepath.Join(tmp, ".local", "state", "doors")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "accent"), []byte("#A855F7\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hex, ok := readDoorsAccent()
	if !ok || hex != "#a855f7" {
		t.Fatalf("expected #a855f7, got %q (ok=%v)", hex, ok)
	}
}
