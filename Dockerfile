FROM golang:alpine AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /hcloud-pricing-exporter .

# Static binary only: no shell, no toolchain, runs as a non-root user.
FROM gcr.io/distroless/static:nonroot
COPY --from=build /hcloud-pricing-exporter /hcloud-pricing-exporter
ENTRYPOINT ["/hcloud-pricing-exporter"]
