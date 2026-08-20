FROM golang:1.25-alpine AS builder

RUN apk add --no-cache build-base

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api-iau2 ./cmd/api-iau2/main.go

FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ffmpeg mailcap tzdata sqlite-libs libc6-compat

# Copy binary
COPY --from=builder /app/api-iau2 /app/api-iau2

# Copy frontend assets
COPY public ./public
COPY web ./web

# Setup artifacts dir for sqlite db
RUN mkdir -p /app/artifacts && chmod 777 /app/artifacts

EXPOSE 4001

ENTRYPOINT ["./api-iau2"]
