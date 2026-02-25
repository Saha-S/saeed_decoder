# Testing

## 1. Test scope
- Service layer: `app/internal/service/art_service.go`
- Repository behavior through service tests: `app/internal/repository/text_art_repository.go`

## 2. What is tested
- Business rules for mode routing (decode/encode)
- Validation logic for malformed input
- Error scenarios (unbalanced brackets, malformed segments)
- Successful decode and encode scenarios

## 3. What is intentionally not tested
- CLI argument parsing and output printing in `app/cmd/main.go`
- Configuration loading edge cases in `app/config/config.go`

Reason: these are presentation/config concerns; core correctness is validated in service and repository behavior.

## 4. How to run tests

```bash
make test
```

Or:

```bash
cd app
go test ./...
```
