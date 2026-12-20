package main

import (
	"runtime/debug"
	"testing"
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
