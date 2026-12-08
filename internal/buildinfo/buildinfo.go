// Package buildinfo reports what is running. Values come from the Go build
// metadata, so a binary built from a git checkout knows its revision without
// any ldflags. A release build can override Version, Commit and Built.
package buildinfo

import (
	"runtime"
	"runtime/debug"
)

var (
	Version = "dev"
	Commit  = ""
	Built   = ""
)

// Info is what GET /v1/meta returns.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Built   string `json:"built"`
	Go      string `json:"go"`
}

// Read returns the build metadata embedded in the binary. It is cheap enough to
// call once at start-up; callers should keep the result.
func Read() Info {
	i := Info{Version: Version, Commit: Commit, Built: Built, Go: runtime.Version()}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return i
	}
	if i.Version == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		i.Version = bi.Main.Version
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if i.Commit == "" {
				i.Commit = s.Value
			}
		case "vcs.time":
			if i.Built == "" {
				i.Built = s.Value
			}
		}
	}
	return i
}
