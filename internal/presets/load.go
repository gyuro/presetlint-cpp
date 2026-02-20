package presets

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type PresetType string

const (
	ConfigurePreset PresetType = "configure"
	BuildPreset     PresetType = "build"
	TestPreset      PresetType = "test"
	PackagePreset   PresetType = "package"
	WorkflowPreset  PresetType = "workflow"
)

type SourceKind string

const (
	SourceProject SourceKind = "project"
	SourceUser    SourceKind = "user"
)

type Preset struct {
	Name   string
	Type   PresetType
	Source SourceKind
	Raw    map[string]any
}

type Document struct {
	Path    string
	Source  SourceKind
	Presets []Preset
}

type LoadResult struct {
	Root      string
	Documents []Document
}

type rawDocument struct {
	Configure []map[string]any `json:"configurePresets"`
	Build     []map[string]any `json:"buildPresets"`
	Test      []map[string]any `json:"testPresets"`
	Package   []map[string]any `json:"packagePresets"`
	Workflow  []map[string]any `json:"workflowPresets"`
}

func Load(root string) (LoadResult, error) {
	var docs []Document

	projectPath := filepath.Join(root, "CMakePresets.json")
	if d, ok, err := loadOne(projectPath, SourceProject); err != nil {
		return LoadResult{}, err
	} else if ok {
		docs = append(docs, d)
	}

	userPath := filepath.Join(root, "CMakeUserPresets.json")
	if d, ok, err := loadOne(userPath, SourceUser); err != nil {
		return LoadResult{}, err
	} else if ok {
		docs = append(docs, d)
	}

	if len(docs) == 0 {
		return LoadResult{}, fmt.Errorf("no preset files found under %s", root)
	}

	return LoadResult{Root: root, Documents: docs}, nil
}

func loadOne(path string, source SourceKind) (Document, bool, error) {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Document{}, false, nil
		}
		return Document{}, false, fmt.Errorf("stat %s: %w", path, err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return Document{}, false, fmt.Errorf("read %s: %w", path, err)
	}

	var rd rawDocument
	if err := json.Unmarshal(b, &rd); err != nil {
		return Document{}, false, fmt.Errorf("parse %s: %w", path, err)
	}

	doc := Document{Path: path, Source: source}
	doc.Presets = append(doc.Presets, convert(rd.Configure, ConfigurePreset, source)...)
	doc.Presets = append(doc.Presets, convert(rd.Build, BuildPreset, source)...)
	doc.Presets = append(doc.Presets, convert(rd.Test, TestPreset, source)...)
	doc.Presets = append(doc.Presets, convert(rd.Package, PackagePreset, source)...)
	doc.Presets = append(doc.Presets, convert(rd.Workflow, WorkflowPreset, source)...)

	return doc, true, nil
}

func convert(raw []map[string]any, pt PresetType, source SourceKind) []Preset {
	out := make([]Preset, 0, len(raw))
	for _, p := range raw {
		name, _ := p["name"].(string)
		if name == "" {
			continue
		}
		out = append(out, Preset{Name: name, Type: pt, Source: source, Raw: p})
	}
	return out
}
