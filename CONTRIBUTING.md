# Contributing to ProbeTrail

Thank you for your interest in contributing to **ProbeTrail**!

## Development Environment

ProbeTrail uses **Nix** (`shell.nix`) for a reproducible development environment:

```bash
nix-shell
```

This provides Go, `golangci-lint`, `sqlite`, `graphviz`, and standard Linux build tools.

## Workflow

1. **Issues**: Check existing issues or open a new issue describing the feature or bug.
2. **Branching**: Never commit directly to `main`. Create a descriptive feature branch:
   ```bash
   git checkout -b feat/your-feature-name
   ```
3. **Commits**: Write clear, concise commit messages (e.g., `feat(sysfs): add USB device discovery`).
4. **Testing**: Run all unit and integration tests before opening a PR:
   ```bash
   go test -v -race ./...
   ```
5. **Pull Requests**: Open a PR referencing the related issue (`Closes #<issue-number>`). Ensure all CI checks (tests, lint, CodeQL) pass before merging.
6. **Cleanup**: Delete feature branches after they are merged into `main`.

## Code Style

- Follow standard `gofmt` formatting.
- Keep functions small, single-purpose, and well-documented.
- Never invent root causes in diagnostic rules; distinguish confirmed failures, likely causes, and missing evidence.
