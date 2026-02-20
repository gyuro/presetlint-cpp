package analyzer

import (
	"testing"

	"github.com/gyuro/presetlint-cpp/internal/presets"
)

func TestMissingParentAndCycle(t *testing.T) {
	load := presets.LoadResult{
		Root: "/repo",
		Documents: []presets.Document{{
			Path:   "/repo/CMakePresets.json",
			Source: presets.SourceProject,
			Presets: []presets.Preset{
				{Name: "a", Type: presets.ConfigurePreset, Source: presets.SourceProject, Raw: map[string]any{"name": "a", "inherits": "missing"}},
				{Name: "b", Type: presets.ConfigurePreset, Source: presets.SourceProject, Raw: map[string]any{"name": "b", "inherits": "c"}},
				{Name: "c", Type: presets.ConfigurePreset, Source: presets.SourceProject, Raw: map[string]any{"name": "c", "inherits": "b"}},
			},
		}},
	}
	rep := New().Analyze(load)
	if rep.Errors < 2 {
		t.Fatalf("expected at least 2 errors, got %d", rep.Errors)
	}
	assertHasCode(t, rep, "MISSING_PARENT")
	assertHasCode(t, rep, "INHERITANCE_CYCLE")
}

func TestInvalidCrossFileInheritance(t *testing.T) {
	load := presets.LoadResult{Root: "/repo", Documents: []presets.Document{
		{Path: "/repo/CMakePresets.json", Source: presets.SourceProject, Presets: []presets.Preset{{Name: "project", Type: presets.ConfigurePreset, Source: presets.SourceProject, Raw: map[string]any{"name": "project", "inherits": "userbase"}}}},
		{Path: "/repo/CMakeUserPresets.json", Source: presets.SourceUser, Presets: []presets.Preset{{Name: "userbase", Type: presets.ConfigurePreset, Source: presets.SourceUser, Raw: map[string]any{"name": "userbase"}}}},
	}}
	rep := New().Analyze(load)
	assertHasCode(t, rep, "INVALID_CROSS_FILE_INHERITANCE")
}

func TestConfigurePortabilityWarnings(t *testing.T) {
	load := presets.LoadResult{Root: "/repo", Documents: []presets.Document{{
		Path: "/repo/CMakePresets.json", Source: presets.SourceProject, Presets: []presets.Preset{{
			Name: "cfg", Type: presets.ConfigurePreset, Source: presets.SourceProject,
			Raw: map[string]any{"name": "cfg", "binaryDir": "/tmp/build", "generator": "Visual Studio 17 2022", "toolchainFile": "C:\\SDK\\toolchain.cmake"},
		}},
	}}}
	rep := New().Analyze(load)
	assertHasCode(t, rep, "ABSOLUTE_BINARY_DIR")
	assertHasCode(t, rep, "PLATFORM_LOCKED_GENERATOR")
	assertHasCode(t, rep, "SUSPICIOUS_PATH")
}

func assertHasCode(t *testing.T, rep Report, code string) {
	t.Helper()
	for _, f := range rep.Findings {
		if f.Code == code {
			return
		}
	}
	t.Fatalf("expected finding code %s, got %#v", code, rep.Findings)
}
