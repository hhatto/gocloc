package gocloc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetShebang(t *testing.T) {
	lang := "py"
	shebang := "#!/usr/bin/env python"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetShebangWithSpace(t *testing.T) {
	lang := "py"
	shebang := "#! /usr/bin/env python"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetShebangBashWithEnv(t *testing.T) {
	lang := "bash"
	shebang := "#!/usr/bin/env bash"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetShebangBash(t *testing.T) {
	lang := "bash"
	shebang := "#!/usr/bin/bash"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetShebangBashWithSpace(t *testing.T) {
	lang := "bash"
	shebang := "#! /usr/bin/bash"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetShebangPlan9Shell(t *testing.T) {
	lang := "plan9sh"
	shebang := "#!/usr/rc"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetShebangStartDot(t *testing.T) {
	lang := "pl"
	shebang := "#!./perl -o"

	s, ok := getShebang(shebang)
	if !ok {
		t.Errorf("invalid logic. shebang=[%v]", shebang)
	}

	if lang != s {
		t.Errorf("invalid logic. lang=[%v] shebang=[%v]", lang, s)
	}
}

func TestGetFileTypeWithShebang(t *testing.T) {
	tests := []struct {
		name     string
		shebang  string
		expected string
	}{
		{"cli.js", "#!/usr/bin/env node", "JavaScript"},
		{"cli", "#!/usr/bin/env node", "JavaScript"},
		{"rules", "#!/usr/bin/make -f", "Makefile"},
		{"script.py", "#!/usr/bin/env -S uv run", "Python"},
		{"script.jl", "#!/usr/bin/env julia", "Julia"},
		{"script.tcl", "#!/usr/bin/tclsh", "Tcl/Tk"},
		{"script.sh", "#!/bin/bash", "BASH"}, // a known interpreter wins over the extension
		{"script", "#!/usr/bin/env unknown", ""},
	}
	dir := t.TempDir()
	for _, tt := range tests {
		t.Run(tt.name+" "+tt.shebang, func(t *testing.T) {
			path := filepath.Join(dir, tt.name)
			if err := os.WriteFile(path, []byte(tt.shebang+"\n"), 0o600); err != nil {
				t.Fatalf("os.WriteFile() error. err=[%v]", err)
			}

			ext, _ := getFileType(path, NewClocOptions())
			if lang := Exts[ext]; lang != tt.expected {
				t.Errorf("invalid logic. lang=[%v] expected=[%v] ext=[%v]", lang, tt.expected, ext)
			}
		})
	}
}
