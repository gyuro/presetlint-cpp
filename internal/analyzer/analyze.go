package analyzer

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/gyuro/presetlint-cpp/internal/presets"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type Finding struct {
	Severity   Severity `json:"severity"`
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	PresetType string   `json:"presetType,omitempty"`
	PresetName string   `json:"presetName,omitempty"`
	File       string   `json:"file,omitempty"`
}

type Report struct {
	Root     string    `json:"root"`
	Errors   int       `json:"errors"`
	Warnings int       `json:"warnings"`
	Findings []Finding `json:"findings"`
}

type Analyzer struct{}

func New() *Analyzer { return &Analyzer{} }

type node struct {
	preset presets.Preset
	file   string
}

func (a *Analyzer) Analyze(load presets.LoadResult) Report {
	rep := Report{Root: load.Root}
	buckets := map[presets.PresetType]map[string]node{}

	for _, d := range load.Documents {
		for _, p := range d.Presets {
			if buckets[p.Type] == nil {
				buckets[p.Type] = map[string]node{}
			}
			buckets[p.Type][p.Name] = node{preset: p, file: d.Path}
		}
	}

	for pt, entries := range buckets {
		parents := map[string][]string{}
		for name, n := range entries {
			inh := getInherits(n.preset.Raw)
			parents[name] = inh
			for _, parent := range inh {
				parentNode, ok := entries[parent]
				if !ok {
					rep.add(Finding{Severity: SeverityError, Code: "MISSING_PARENT", Message: fmt.Sprintf("preset %q inherits missing parent %q", name, parent), PresetType: string(pt), PresetName: name, File: n.file})
					continue
				}
				if n.preset.Source == presets.SourceProject && parentNode.preset.Source == presets.SourceUser {
					rep.add(Finding{Severity: SeverityError, Code: "INVALID_CROSS_FILE_INHERITANCE", Message: fmt.Sprintf("project preset %q inherits from user preset %q", name, parent), PresetType: string(pt), PresetName: name, File: n.file})
				}
			}

			a.checkUnresolvedEnv(&rep, n, pt)
			if pt == presets.ConfigurePreset {
				a.checkConfigurePortability(&rep, n)
			}
		}
		for _, cyc := range detectCycles(parents) {
			rep.add(Finding{Severity: SeverityError, Code: "INHERITANCE_CYCLE", Message: fmt.Sprintf("inheritance cycle detected: %s", strings.Join(cyc, " -> ")), PresetType: string(pt)})
		}
	}

	return rep
}

func (r *Report) add(f Finding) {
	r.Findings = append(r.Findings, f)
	if f.Severity == SeverityError {
		r.Errors++
	} else {
		r.Warnings++
	}
}

func getInherits(raw map[string]any) []string {
	v, ok := raw["inherits"]
	if !ok {
		return nil
	}
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s, ok := item.(string)
			if ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func detectCycles(parents map[string][]string) [][]string {
	visited := map[string]int{}
	var cycles [][]string
	var stack []string
	var dfs func(string)

	dfs = func(n string) {
		if visited[n] == 1 {
			idx := -1
			for i := range stack {
				if stack[i] == n {
					idx = i
					break
				}
			}
			if idx >= 0 {
				cycle := append([]string{}, stack[idx:]...)
				cycle = append(cycle, n)
				cycles = append(cycles, cycle)
			}
			return
		}
		if visited[n] == 2 {
			return
		}
		visited[n] = 1
		stack = append(stack, n)
		for _, p := range parents[n] {
			if _, ok := parents[p]; ok {
				dfs(p)
			}
		}
		stack = stack[:len(stack)-1]
		visited[n] = 2
	}

	for n := range parents {
		dfs(n)
	}
	return cycles
}

var envRe = regexp.MustCompile(`\$(p?env)\{([^}]+)\}`)

func (a *Analyzer) checkUnresolvedEnv(rep *Report, n node, pt presets.PresetType) {
	walkStrings(n.preset.Raw, func(s string) {
		matches := envRe.FindAllStringSubmatch(s, -1)
		for _, m := range matches {
			name := m[2]
			if _, ok := os.LookupEnv(name); !ok {
				rep.add(Finding{Severity: SeverityWarning, Code: "UNRESOLVED_ENV", Message: fmt.Sprintf("unresolved %s{%s} in preset %q", m[1], name, n.preset.Name), PresetType: string(pt), PresetName: n.preset.Name, File: n.file})
			}
		}
	})
}

func (a *Analyzer) checkConfigurePortability(rep *Report, n node) {
	binaryDir, _ := n.preset.Raw["binaryDir"].(string)
	if binaryDir != "" && filepath.IsAbs(binaryDir) {
		rep.add(Finding{Severity: SeverityWarning, Code: "ABSOLUTE_BINARY_DIR", Message: fmt.Sprintf("configure preset %q uses absolute binaryDir: %s", n.preset.Name, binaryDir), PresetType: string(presets.ConfigurePreset), PresetName: n.preset.Name, File: n.file})
	}
	gen, _ := n.preset.Raw["generator"].(string)
	if gen != "" && isPlatformLockedGenerator(gen) {
		rep.add(Finding{Severity: SeverityWarning, Code: "PLATFORM_LOCKED_GENERATOR", Message: fmt.Sprintf("configure preset %q uses platform-locked generator %q", n.preset.Name, gen), PresetType: string(presets.ConfigurePreset), PresetName: n.preset.Name, File: n.file})
	}
	walkStrings(n.preset.Raw, func(s string) {
		if suspiciousPathAssumption(s) {
			rep.add(Finding{Severity: SeverityWarning, Code: "SUSPICIOUS_PATH", Message: fmt.Sprintf("configure preset %q contains suspicious path assumption: %s", n.preset.Name, s), PresetType: string(presets.ConfigurePreset), PresetName: n.preset.Name, File: n.file})
		}
	})
}

func walkStrings(v any, fn func(string)) {
	switch t := v.(type) {
	case string:
		fn(t)
	case []any:
		for _, it := range t {
			walkStrings(it, fn)
		}
	case map[string]any:
		for _, it := range t {
			walkStrings(it, fn)
		}
	}
}

func isPlatformLockedGenerator(g string) bool {
	locks := []string{"Visual Studio", "Xcode", "NMake Makefiles", "MinGW Makefiles"}
	for _, l := range locks {
		if strings.Contains(g, l) {
			return true
		}
	}
	return false
}

func suspiciousPathAssumption(s string) bool {
	if strings.HasPrefix(s, "C:\\") || strings.HasPrefix(s, "D:\\") {
		return true
	}
	if strings.HasPrefix(s, "/Users/") || strings.HasPrefix(s, "/home/") {
		return true
	}
	if runtime.GOOS != "windows" && strings.Contains(s, "\\") && strings.Contains(s, ":") {
		return true
	}
	if strings.Contains(strings.ToLower(s), "program files") {
		return true
	}
	return false
}
