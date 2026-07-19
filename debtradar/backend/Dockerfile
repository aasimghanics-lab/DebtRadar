# --- Build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/debtradar-server .

# --- Runtime stage: minimal, non-root, distroless-style footprint ---
FROM alpine:3.20
RUN adduser -D -u 10001 appuser
COPY --from=build /out/debtradar-server /usr/local/bin/debtradar-server
USER appuser
ENV PORT=8080
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/healthz || exit 1
ENTRYPOINT ["/usr/local/bin/debtradar-server"]
