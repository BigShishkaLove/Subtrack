FROM golang:1.25-alpine AS build
ENV CGO_ENABLED=0 \
    GOOS=linux
WORKDIR /src

COPY backend/go.* ./
RUN --mount=type=secret,id=build_ca,target=/etc/ssl/certs/ca-certificates.crt go mod download

COPY backend/ ./
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget \
    && adduser -D -H -u 10001 app

WORKDIR /app
COPY --from=build /out/server /app/server
COPY --chmod=0555 api /app/api

ENV HTTP_ADDR=:8080 \
    OPENAPI_PATH=/app/api/openapi.yaml
EXPOSE 8080
USER app

ENTRYPOINT ["/app/server"]
