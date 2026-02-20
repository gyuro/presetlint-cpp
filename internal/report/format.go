package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/gyuro/presetlint-cpp/internal/analyzer"
)

func WriteHuman(w io.Writer, rep analyzer.Report) error {
	if _, err := fmt.Fprintf(w, "presetlint: %s\n", rep.Root); err != nil {
		return err
	}
	if len(rep.Findings) == 0 {
		_, err := fmt.Fprintln(w, "✓ no issues found")
		return err
	}
	for _, f := range rep.Findings {
		loc := strings.TrimSpace(strings.Join([]string{f.File, f.PresetType, f.PresetName}, " "))
		if loc != "" {
			loc = " (" + loc + ")"
		}
		if _, err := fmt.Fprintf(w, "- [%s] %s: %s%s\n", strings.ToUpper(string(f.Severity)), f.Code, f.Message, loc); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "\nSummary: %d error(s), %d warning(s)\n", rep.Errors, rep.Warnings)
	return err
}

func WriteJSON(w io.Writer, rep analyzer.Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
