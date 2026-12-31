package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestEmbeddedSkill(t *testing.T) {
	var b bytes.Buffer
	if err := run(context.Background(), []string{"skill"}, &b); err != nil {
		t.Fatal(err)
	}
	want, e := os.ReadFile("SKILL.md")
	if e != nil || !bytes.Equal(want, b.Bytes()) {
		t.Fatal("skill differs from source", e)
	}
}
func TestMagpieConfigHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	config := filepath.Join(home, "custom config")
	t.Setenv("XDG_CONFIG_HOME", config)
	library := filepath.Join(config, "magpie", "library", "skills", "xhs")
	if err := os.MkdirAll(library, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "magpie"), []byte("#!/bin/sh\n[ \"$*\" = 'library sync' ]\n"), 0700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(context.Background(), []string{"skill", "install"}, &out); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(library, "SKILL.md")
	if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, skill) {
		t.Fatal(path, err)
	}
}

func TestSkillInstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", t.TempDir())
	install := func() error { return run(context.Background(), []string{"skill", "install"}, &bytes.Buffer{}) }
	for i := 0; i < 2; i++ {
		if e := install(); e != nil {
			t.Fatal(e)
		}
	}
	p := filepath.Join(home, ".agents", "skills", "xhs", "SKILL.md")
	b, e := os.ReadFile(p)
	if e != nil || !bytes.Contains(b, []byte("name: xhs")) {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, []byte("custom"), 0600); e != nil {
		t.Fatal(e)
	}
	if install() == nil {
		t.Fatal("overwrote local changes")
	}
	b, _ = os.ReadFile(p)
	if string(b) != "custom" {
		t.Fatal("lost user data")
	}
}
