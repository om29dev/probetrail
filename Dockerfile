# Build stage
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git gcc musl-dev sqlite-dev

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /probetrail ./cmd/probetrail

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates sqlite-libs udev

COPY --from=builder /probetrail /usr/local/bin/probetrail

ENTRYPOINT ["probetrail"]
