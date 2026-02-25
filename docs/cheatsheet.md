# Project cheat sheet

## Request flow
- Request enters CLI entry at `app/cmd/main.go`
- CLI builds `domain.Request` in `parseArgs`
- Service executes business logic in `service.ArtService.Execute`
- Repository performs technical encode/decode access via `repository.ArtRepository`
- CLI prints output or `Error`

## Error handling
- Errors are wrapped using `fmt.Errorf` for unsupported mode cases in service
- Domain validation errors are returned from `service.ArtService.Execute` and repository decode operations
- CLI boundary prints `Error` for invalid requests and execution failures

## Configuration
- Configuration is loaded from environment variables by `app/config/config.go`
- Default mode is provided by config package (`decode` unless `ART_DECODER_DEFAULT_MODE=encode`)

## Algorithms

### Algorithm for Decode (single line)
1. Read characters left to right.
2. If current character is not `[`, append it directly.
3. If current character is `[`, find the matching `]`.
4. Split content by the first space.
5. Validate count and repeated text.
6. Repeat the text `count` times.
7. Continue until input ends.
8. Return decoded output or validation error.

### Algorithm for Encode (single line)
1. Read input as runes.
2. Count consecutive equal runes.
3. If count is greater than 1, output bracketed form.
4. If count is 1, output the rune directly.
5. Continue until the end.
6. Return encoded string.

### Algorithm for Multi-line processing
1. Receive CLI command and parse flags.
2. Validate request and mode in service.
3. Split input by literal `\\n` when multiline is enabled.
4. Execute decode or encode for each line.
5. Stop and return error immediately if any line fails.
6. Join processed lines with newline and return success.

## Layer responsibilities
- `cmd`: parse input, wire dependencies, print output
- `service`: business rules and validation
- `repository`: technical encode/decode logic
- `domain`: stable types and domain errors

## Decisions and trade-offs
- Decision: service depends on repository interface, not concrete implementation.
- Trade-off: in-process repository keeps scope simple but does not persist data externally.

## Feature list
- Mandatory: Decode art string, Encode art string, Multi-line processing, Error output for invalid input
- Extra: Input validation in service layer, Environment-based default mode configuration, Service layer unit tests
