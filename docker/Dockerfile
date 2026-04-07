FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o did-service ./cmd

FROM alpine:latest
WORKDIR /app
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/did-service /app/did-service
COPY --from=builder /app/docs /app/docs
EXPOSE 8080
CMD ["/app/did-service"]
