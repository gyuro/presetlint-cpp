# presetlint-cpp

`presetlint` is a fast CLI linter for `CMakePresets.json` and `CMakeUserPresets.json` compatibility checks.

## What it checks

- Preset inheritance graph resolution
- Missing parent preset references
- Invalid cross-file inheritance (project presets inheriting from user presets)
- Unresolved `$env{}` / `$penv{}` placeholders
- Configure preset portability pitfalls:
  - absolute `binaryDir`
  - platform-locked generators (e.g. Visual Studio / Xcode)
  - suspicious platform-specific path assumptions

## Install / Build

```bash
go build ./cmd/presetlint
```

## Usage

```bash
# default root: current directory
presetlint

# lint a specific repo root
presetlint --root /path/to/repo

# CI-friendly JSON output
presetlint --json
```

## Exit codes

- `0`: no errors found (warnings allowed)
- `1`: one or more lint errors found
- `2`: runtime/input failure (e.g., invalid JSON, no presets file)

## Example output

Human-readable:

```text
presetlint: /path/to/repo
- [ERROR] MISSING_PARENT: preset "linux" inherits missing parent "base"
- [WARNING] ABSOLUTE_BINARY_DIR: configure preset "dev" uses absolute binaryDir: /tmp/build

Summary: 1 error(s), 1 warning(s)
```

JSON:

```json
{
  "root": "/path/to/repo",
  "errors": 1,
  "warnings": 1,
  "findings": [
    {
      "severity": "error",
      "code": "MISSING_PARENT",
      "message": "preset \"linux\" inherits missing parent \"base\"",
      "presetType": "configure",
      "presetName": "linux",
      "file": "/path/to/repo/CMakePresets.json"
    }
  ]
}
```
