# ---- Stage 1: Build the Go binary ----
FROM golang:1.22 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# ---- Stage 2: Run lightweight container ----
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/main .
COPY templates ./templates
COPY static ./static

# Expose web port
EXPOSE 8080

# Start app
CMD ["./main"]

