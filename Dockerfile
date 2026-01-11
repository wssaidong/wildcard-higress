# Multi-platform build for Linux ARM64
# syntax=docker/dockerfile:1.4
FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS builder

WORKDIR /app

# Set Go proxy for China
ENV GOPROXY=https://goproxy.cn,direct

ARG TARGETOS
ARG TARGETARCH

# Copy go module files first (better layer caching)
COPY go.mod go.sum ./

# Download dependencies with cache mount
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Copy source code
COPY . .

# Build for target platform (remove -a for faster builds)
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH CGO_ENABLED=0 go build -o manager main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /

COPY --from=builder /app/manager .

USER 65532:65532

EXPOSE 8080 8081

ENTRYPOINT ["/manager"]
