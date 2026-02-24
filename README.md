# melange-lsp

Language Server Protocol (LSP) implementation for [melange](https://github.com/chainguard-dev/melange) configuration files.

> **Note:** This project has been developed entirely by LLMs — primarily [Claude](https://claude.ai) (Anthropic), with contributions from Qwen and others. Human involvement has been limited to direction, review, and testing.

## What is melange?

Melange is a declarative APK package build system using YAML-based pipeline configurations. It's commonly used with Wolfi and Alpine Linux ecosystems for building secure software artifacts.

## Features

- **Completions** — config keys, pipeline names (`fetch`, `git-checkout`, etc.), and subpackage fields
- **Diagnostics** — validation via melange's own parser, surfacing real parse errors
- **Hover** — resolved values for `${{...}}` variable expressions (built-in vars, user `vars:`, `range:` keys)
- **Document symbols** — package metadata, pipeline steps, subpackages
- **Document sync** — full text synchronization on open/change/close

Early development — see `docs/PLAN.md` for the phased roadmap.

## Building

```bash
make build
```

## Development

```bash
make fmt    # Format code
make lint   # Run linters
make test   # Run tests (Go unit + LSP integration)
```
