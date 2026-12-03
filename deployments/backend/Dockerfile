FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY backend/go.* ./
RUN --mount=type=secret,id=build_ca,target=/etc/ssl/certs/ca-certificates.crt go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /subtrack ./cmd/server
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /subtrack /usr/local/bin/subtrack
COPY --chmod=0555 api /app/api
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/subtrack"]
