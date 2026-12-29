FROM golang:1.27.5-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/simplebank .

FROM alpine:3.25.1
WORKDIR /app
COPY --from=builder /out/simplebank ./simplebank
COPY db/migration ./db/migration
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/app/simplebank"]
