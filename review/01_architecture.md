# Architecture

## Style
Layered architecture (practical clean architecture for CLI).

## Layers and responsibilities
- `app/cmd/main.go`: CLI parsing, wiring, output
- `app/config/config.go`: environment-dependent settings
- `app/internal/domain/art.go`: entities/types/domain error
- `app/internal/service/art_service.go`: business rules and workflows
- `app/internal/repository/art_repository.go`: repository interface
- `app/internal/repository/text_art_repository.go`: concrete repository implementation

## Dependency direction
`app/cmd/main.go` → `app/internal/service/art_service.go` → `app/internal/repository/art_repository.go`

`app/internal/repository/text_art_repository.go` implements `ArtRepository`.

Domain types are shared downward (`domain` does not depend on service/repository).

## Diagram
See `review/diagrams/architecture.png`.
