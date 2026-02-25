# Design Decisions

## Decision: Use repository interface in service
- Context: Service needs decode/encode access without depending on concrete infrastructure.
- Reason: Interface-based dependency inversion keeps use cases testable and flexible.
- Alternatives: Service directly depends on `TextArtRepository`.
- Why rejected: Tight coupling increases change impact and reduces architectural clarity.

## Decision: Separate domain, service, and repository folders
- Context: Reviewer should identify responsibilities quickly and verify flow.
- Reason: Single responsibility per layer and explicit dependency direction.
- Alternatives: Keep all logic in one `internal` package file.
- Why rejected: Responsibilities become mixed and harder to defend during review.

## Decision: Keep file/technical logic out of service
- Context: Business rules and technical implementation can drift together in small projects.
- Reason: Service should coordinate use cases only; repository handles encode/decode technical details.
- Alternatives: Put decode/encode implementation into service.
- Why rejected: Violates separation of concerns and makes service harder to maintain.

## Decision: Keep CLI-only presentation
- Context: Project needs to be beginner-friendly and reviewable.
- Reason: CLI is simple, direct, and keeps architecture demonstration focused.
- Alternatives: Build HTTP API or web interface.
- Why rejected: Adds non-essential complexity for this scope.
