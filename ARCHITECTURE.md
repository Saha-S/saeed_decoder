# Architecture overview

Request flow (CLI):

CLI command parsing (`app/cmd/main.go`) → Service (`app/internal/service/art_service.go`) → Repository (`app/internal/repository/text_art_repository.go`) → Output

## Responsibilities of each layer

### CLI entry (`app/cmd`)
- Parse command arguments
- Load configuration
- Wire dependencies
- Call service and print output

### Service layer (`app/internal/service`)
- Business rules
- Validation
- Use-case orchestration

### Repository layer (`app/internal/repository`)
- Technical encode/decode access logic
- No business decisions

### Domain layer (`app/internal/domain`)
- Domain entities and types
- Intrinsic domain error type
- No framework or storage dependencies

## Dependency rules

- CLI may depend on config, service, repository, and domain types.
- Service may depend on domain and repository interfaces.
- Repository may depend on domain types.
- Repository must not depend on service.
- Domain must not depend on service or repository.

## Package visibility

All business logic is placed under `app/internal` to prevent usage from outside the Go module.
