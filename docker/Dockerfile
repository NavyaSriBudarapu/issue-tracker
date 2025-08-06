#stage 1
FROM golang:1.24.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o server ./cmd/server/main.go

# stage 2
FROM alpine:latest

LABEL maintainer="navya"
LABEL description="issue tracker server"

WORKDIR /app

#copy the compiled executable from the builder stage
COPY --from=builder /app/server .
COPY cmd/server/config.json ./cmd/server/config.json

# copy your .env file into container
COPY .env .env

#expose the ports
EXPOSE 50051
EXPOSE 8080

#run the executable
CMD ["./server"]

# FROM golang:1.24.3-alpine

# WORKDIR /app

# # Copy and download Go modules first (better caching)
# COPY go.mod go.sum ./
# RUN go mod download

# # Now copy the entire app
# COPY . .

# # Explicitly copy config.json (optional, for clarity; technically already included above)
# COPY cmd/server/config.json ./config.json
# # Expose gRPC port
# EXPOSE 50051
# EXPOSE 8080

# # Run the application
# CMD ["go", "run", "./cmd/server/main.go"]
