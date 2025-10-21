# Step 1: Build stage
FROM golang:1.21 AS builder

WORKDIR /app
COPY . .

# Initialize Go module (only if not existing)
RUN go mod tidy || go mod init starter && go mod tidy

# Build the Go app
RUN go build -o main .

# Step 2: Run stage
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
