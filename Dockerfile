# Stage 1: build static binary
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /fhl-bible-go \
    ./cmd/fhl-bible-go

# Stage 2: minimal distroless image
FROM gcr.io/distroless/static-debian12
COPY --from=builder /fhl-bible-go /fhl-bible-go
ENTRYPOINT ["/fhl-bible-go"]
