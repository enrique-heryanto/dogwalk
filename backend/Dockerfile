# Build stage: compile both binaries (api, worker) as static executables.
FROM golang:1.26.5-alpine AS builder

WORKDIR /src

# Dependencies first, so source edits don't re-download modules.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker \
 && mkdir -p /out/uploads

# Runtime stage: just the binaries on a minimal base (CA certs included).
FROM alpine:3.24.1

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app
COPY --from=builder /out/api /out/worker /app/
# Owned by the app user so a fresh named volume mounted here inherits it.
COPY --from=builder --chown=app:app /out/uploads /app/uploads

USER app
EXPOSE 8080
CMD ["/app/api"]
