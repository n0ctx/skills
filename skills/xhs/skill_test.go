package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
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
