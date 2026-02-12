# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum config/config.json ./
RUN go mod download

COPY . .

RUN go build -o video-streaming main.go

# Run stage
FROM alpine:latest

# Install ffmpeg
RUN apk add --no-cache ffmpeg

WORKDIR /app

COPY --from=builder /app/video-streaming .

EXPOSE 8080

CMD ["./video-streaming"]
