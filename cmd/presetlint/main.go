package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gyuro/presetlint-cpp/internal/analyzer"
	"github.com/gyuro/presetlint-cpp/internal/presets"
	"github.com/gyuro/presetlint-cpp/internal/report"
)

func main() {
	var (
		root     string
		jsonMode bool
	)
	flag.StringVar(&root, "root", ".", "project root directory")
	flag.BoolVar(&jsonMode, "json", false, "emit JSON report")
	flag.Parse()

	absRoot, err := filepath.Abs(root)
	if err != nil {
		fatalf("failed to resolve root: %v", err)
	}

	load, err := presets.Load(absRoot)
	if err != nil {
		if jsonMode {
			_, _ = fmt.Fprintf(os.Stderr, "{\"error\":%q}\n", err.Error())
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "presetlint: %v\n", err)
		}
		os.Exit(2)
	}

	rep := analyzer.New().Analyze(load)
	if jsonMode {
		err = report.WriteJSON(os.Stdout, rep)
	} else {
		err = report.WriteHuman(os.Stdout, rep)
	}
	if err != nil {
		fatalf("failed to write output: %v", err)
	}

	if rep.Errors > 0 {
		os.Exit(1)
	}
}

func fatalf(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, "presetlint: "+format+"\n", args...)
	os.Exit(2)
}
