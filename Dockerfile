FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY . /app
RUN go mod download
RUN go build -o build/traefik-acme .

# Use a minimal image for the final container
FROM scratch

LABEL org.opencontainers.image.source=https://github.com/andrey4d/traefik-acme
LABEL org.opencontainers.image.description="A small Go CLI tool that converts a Traefik acme.json file into standalone certificate files"
LABEL org.opencontainers.image.licenses=MIT


COPY --from=builder /app/build/traefik-acme /traefik-acme
ENTRYPOINT ["/traefik-acme"]
