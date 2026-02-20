# Changelog

## [0.1.0] - 2026-02-20

### Added
- Initial `presetlint` CLI MVP
- Human-readable and JSON output modes
- Detection of `CMakePresets.json` and `CMakeUserPresets.json`
- Inheritance graph validation (missing parents, cycles)
- Cross-file inheritance rule checks
- Unresolved `$env{}` / `$penv{}` placeholder detection
- Configure preset portability warnings
- Unit tests for core analyzer behavior
- CI workflow, Makefile, and project documentation
