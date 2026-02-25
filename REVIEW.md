# Project summary

This project is a Go CLI application that decodes and encodes compact art strings. It is organized for easy review, clear separation of responsibilities, and predictable verification. The architecture follows a practical clean layered model.

## Where to start

Entry point:
- `app/cmd/main.go`

Recommended reading order:
1. `app/cmd/main.go`
2. `app/config/config.go`
3. `app/internal/service/art_service.go`
4. `app/internal/repository/art_repository.go`
5. `app/internal/repository/text_art_repository.go`
6. `app/internal/domain/art.go`
7. `app/internal/service/art_service_test.go`

## Project structure

- `app/cmd` — CLI entry point and argument parsing
- `app/config` — environment-dependent configuration
- `app/internal/domain` — domain types and intrinsic domain errors
- `app/internal/service` — business rules and use-case workflows
- `app/internal/repository` — infrastructure implementation for encode/decode access
- `app/pkg` — optional shared utilities (kept minimal)
- `learning` — personal notes, experiments, and draft flowcharts
- `review` — reviewer-facing final documentation and diagrams

## Important design decisions

- Use `internal/domain`, `internal/service`, and `internal/repository` as separate packages.
  - Reason: each layer has one responsibility and one reason to change.
- Keep `main.go` thin and free of business logic.
  - Reason: entry point is easy to review and verify.
- Service depends on repository interface `ArtRepository`.
  - Reason: dependency inversion keeps service independent from concrete implementations.
- Add `config` package for environment-specific default mode.
  - Reason: runtime settings belong outside business logic.

## Design trade-offs

- Optimized for clarity and reviewability, not for maximum performance.
- Uses an in-process repository instead of external storage to keep the learning scope small.
- Uses CLI presentation only; no web or database layers are introduced.

## Assumptions

- Scope is CLI-only and local execution.
- Encoded segments use bracket format with count and value, like `[3 A]`.
- Invalid input should produce `Error` output at the CLI boundary.
