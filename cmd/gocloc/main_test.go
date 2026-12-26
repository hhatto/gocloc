package main

import (
	"io"
	"os"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/hhatto/gocloc"
)

func TestVersionString(t *testing.T) {
	installed := &debug.BuildInfo{Main: debug.Module{Version: "v0.7.0"}}
	checkout := &debug.BuildInfo{
		Main: debug.Module{Version: "(devel)"},
		Settings: []debug.BuildSetting{
			{Key: "vcs", Value: "git"},
			{Key: "vcs.revision", Value: "abcdef123456"},
		},
	}

	for _, tt := range []struct {
		name    string
		version string
		commit  string
		info    *debug.BuildInfo
		want    string
	}{
		{"go install", "", "", installed, "v0.7.0"},
		{"local checkout", "", "", checkout, "dev (abcdef123456)"},
		{"no build info", "", "", nil, "dev"},
		{"release", "0.8.0", "123abcd", nil, "0.8.0 (123abcd)"},
		{"version override", "0.8.0", "", installed, "0.8.0"},
		{"commit override", "", "123abcd", checkout, "dev (123abcd)"},
		{"version with VCS revision", "0.8.0", "", checkout, "0.8.0 (abcdef123456)"},
		{"commit with module version", "", "123abcd", installed, "v0.7.0 (123abcd)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionString(tt.version, tt.commit, tt.info); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEmptyMarkdownByFile(t *testing.T) {
	processor := gocloc.NewProcessor(gocloc.NewDefinedLanguages(), gocloc.NewClocOptions())
	result, err := processor.Analyze([]string{t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}

	// Capture the output of the same builder used by main.
	output, err := os.CreateTemp(t.TempDir(), "markdown")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	oldStdout := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = oldStdout }()
	newOutputBuilder(result, &CmdOptions{ByFile: true, OutputType: OutputTypeMarkdown}).WriteResult()
	if _, err := output.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected a header, separator, blank row and totals, got %q", got)
	}
	for _, tt := range []struct {
		line int
		want []string
	}{
		{0, []string{"File", "files", "blank", "comment", "code"}},
		{3, []string{"TOTAL", "0", "0", "0", "0"}},
	} {
		cells := strings.Split(strings.Trim(lines[tt.line], "|"), "|")
		if len(cells) != len(tt.want) {
			t.Fatalf("expected %d columns, got %q", len(tt.want), lines[tt.line])
		}
		for i, cell := range cells {
			if strings.TrimSpace(cell) != tt.want[i] {
				t.Errorf("line %d column %d: got %q, want %q", tt.line, i, cell, tt.want[i])
			}
		}
	}
}
