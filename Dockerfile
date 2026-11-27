# syntax=docker/dockerfile:1
FROM golang:1.27.4-alpine AS builder

WORKDIR /src
COPY . .

# Static binary (no cgo), so it runs on distroless/static
RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" -o /zipstreamer

# Only the binary, CA certificates and tzdata; runs as uid 65532 (nonroot)
FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=builder /zipstreamer /zipstreamer

# Map the exposed port instead of overriding PORT, e.g. `docker run -p 127.0.0.1:80:4008/tcp zipstreamer`
ENV PORT=4008
EXPOSE 4008

USER nonroot:nonroot
ENTRYPOINT ["/zipstreamer"]
