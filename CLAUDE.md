# CLAUDE.md

## AI Skills

Follow the practices defined in `~/Projects/SiteNetSoft/ai-skills/`:
- `dev-practices/golang/` — Go style, error handling, functions, testing, linting
- `dev-practices/git/` — Git authorship rules, multi-repo workspace patterns

## Project Overview

enjoin is a CLI tool for system state configuration within the Amadla ecosystem. It discovers `enjoin-*` plugins on PATH and delegates configuration tasks to them. Each plugin manages a specific aspect of system state (users, services, firewall, etc.) with OS-aware backends.

**Ecosystem context:** Part of the Amadla tool pipeline (`raise` -> `lay` -> `enjoin` -> `weaver` -> `waiter`). enjoin handles system state configuration distinct from installation (lay) and template generation (weaver). Entity schemas (no "Entity" prefix) live in `Entities/<Type>/`.

## Build Commands

```bash
make build    # Build for current platform
make test     # Run tests
make clean    # Remove build artifacts
```

## Architecture

**UNIX Plugin Protocol:**
```
enjoin apply --from <plugin> -f <data>      →  enjoin-<plugin> apply -f <data>
enjoin validate --from <plugin> -f <data>   →  enjoin-<plugin> validate -f <data>
enjoin plugins                              →  scans PATH for enjoin-* binaries
```

**Plugin Protocol (enjoin-* binaries):**
- `info` subcommand → JSON metadata (name, version, engine, description, supports)
- `apply -f <data>` subcommand → applies system state, outputs results
- `validate -f <data>` subcommand → dry-run validation, outputs what would change
- Exit codes: 0=success, 1=failure, 2=usage error
- Data to stdout, diagnostics to stderr
