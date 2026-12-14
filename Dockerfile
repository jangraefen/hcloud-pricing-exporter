# The build stage runs natively and cross-compiles, so arm images build without emulation.
FROM --platform=$BUILDPLATFORM golang:alpine AS build
ARG TARGETOS TARGETARCH TARGETVARIANT

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} go build -o /hcloud-pricing-exporter .

# Static binary only: no shell, no toolchain, runs as a non-root user.
FROM gcr.io/distroless/static:nonroot
COPY --from=build /hcloud-pricing-exporter /hcloud-pricing-exporter
ENTRYPOINT ["/hcloud-pricing-exporter"]
