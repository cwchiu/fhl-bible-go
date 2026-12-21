# Project Instructions

## Language
- Go 1.27 only.
- Prefer standard library.
- Use idiomatic Go.
- Avoid unnecessary abstractions.

## Architecture
- Keep CLI layer separate from application logic.
- Keep HTTP/API client isolated.
- Business logic must be testable without network access.

## Quality
Every change must pass:

go fmt ./...
go vet ./...
go test ./...

When practical also run:

go test -race ./...

## Documentation
- README.md (zh-TW) and README-en.md must be kept in sync.
