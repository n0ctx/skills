package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed SKILL.md
var skill []byte

func skillCommand(ctx context.Context, args []string, w io.Writer) error {
	if len(args) == 0 {
		_, err := w.Write(skill)
		return err
	}
	replace := len(args) == 2 && args[1] == "--replace"
	if args[0] != "install" || len(args) != 1 && !replace {
		return errors.New("usage: xhs skill [install [--replace]]")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	bin, err := exec.LookPath("magpie")
	if err != nil && !errors.Is(err, exec.ErrNotFound) {
		return err
	}
	shared := filepath.Join(home, ".agents", "skills", "xhs")
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	library := filepath.Join(config, "magpie", "library", "skills", "xhs")
	folder := shared
	var command []string
	if bin != "" {
		if _, e := os.Stat(library); e == nil {
			folder = library
			command = []string{"library", "sync"}
		} else if os.IsNotExist(e) {
			command = []string{"library", "skill", "hand-over", "xhs"}
		} else {
			return e
		}
	}
	if err = writeSkill(folder, replace); err != nil {
		return err
	}
	if bin != "" {
		cmd := exec.CommandContext(ctx, bin, command...)
		if out, e := cmd.CombinedOutput(); e != nil {
			return fmt.Errorf("magpie: %w: %.512s", e, out)
		}
		folder = library
	}
	path := filepath.Join(folder, "SKILL.md")
	if b, e := os.ReadFile(path); e != nil || !bytes.Equal(b, skill) {
		return fmt.Errorf("could not verify %s", path)
	}
	return json.NewEncoder(w).Encode(map[string]any{"skill": path, "magpie": bin != ""})
}

func writeSkill(dir string, replace bool) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "SKILL.md")
	if b, err := os.ReadFile(path); err == nil {
		if bytes.Equal(b, skill) {
			return nil
		}
		if !replace {
			return fmt.Errorf("%s differs; review with xhs skill before running xhs skill install --replace", path)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(dir, ".skill-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(skill)
	if e := f.Close(); err != nil {
		return err
	} else if e != nil {
		return e
	}
	if !replace {
		return os.Link(f.Name(), path)
	}
	return os.Rename(f.Name(), path)
}
