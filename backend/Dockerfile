FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api
RUN CGO_ENABLED=0 go build -trimpath -o /out/seed-admin ./cmd/seed-admin
RUN CGO_ENABLED=0 go build -trimpath -o /out/seed-demo ./cmd/seed-demo

FROM builder AS test
RUN go test ./...
CMD ["go", "test", "./..."]

FROM alpine:3.21 AS volume-seed
RUN mkdir -p /seed/data && chown -R 65532:65532 /seed/data

FROM gcr.io/distroless/static-debian12:nonroot AS runner
WORKDIR /app
COPY --from=builder /out/api /app/api
COPY --from=builder /out/seed-admin /app/seed-admin
COPY --from=builder /out/seed-demo /app/seed-demo
COPY --from=volume-seed --chown=65532:65532 /seed/data /data
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/api"]
