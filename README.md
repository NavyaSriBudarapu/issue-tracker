#  Go Language Global Mentoring Program – Issue Tracker

This project is built as part of the **Go Language Global Mentoring Program**. It is a backend service for managing users, projects, and issues — developed using **Go**, **gRPC**, **REST (grpc-gateway)**, **PostgreSQL**, and **Redis/GCache** with clean architecture and Dockerized setup.

---

## Features

- Create, retrieve, update, and delete:
  - Users
  - Projects
  - Issues
- Dual transport:
  - gRPC server
  - RESTful HTTP API (grpc-gateway)
- PostgreSQL as the main relational database
- Redis caching (with GCache in-memory fallback)
- Separation of concerns using Clean Architecture
- Docker Compose setup for local development

---

## Project Structure

---

## Project Layer Explanation

1. Transport Layer (internal/grpc, internal/http)
    Handles incoming requests (gRPC and HTTP).

    Converts requests to a common format and delegates to the Service layer.

    Uses gRPC auto-generated code or grpc-gateway for HTTP JSON.

2. Service Layer (pkg/service)
    Contains all business logic for users, projects, and issues.

    Interacts with the repository layer and cache layer.

    Pure logic — no transport or database logic here.

3. Repository Layer
    Implements data persistence using:

    PostgreSQL (via GORM)

    Memdb

    Exposes interfaces so storage can be swapped easily.

4. Cache Layer (pkg/cache)
    Responsible for caching entities (users, projects, issues).

    Two interchangeable implementations:

        Redis for real caching in production

        GCache as in-memory fallback

    Encapsulates TTL and invalidation logic.

5. Model Layer (pkg/models)
    Defines data structures (e.g., User, Project, Issue) shared across layers.


6. Setup Layer (pkg/setup)
    Dependency Injection (DI) and wiring:

    Initialize DB and Redis connections

    Wire service + repo + cache together

    Ensures separation of initialization vs runtime logic.

## Requirements

    Go 1.21+

    Docker & Docker Compose

    protoc compiler (for .proto file generation)

    Optional: grpcurl or curl or postman for testing

---

## Installation and Running the Project

### Option 1: Run via Docker Compose (Recommended)

#### Requirements:

    * Docker & Docker Compose
    * No need to install Go, Postgres, or Redis locally

#### Environment Setup (Docker)

    Docker Compose automatically uses the `.env.docker` file, which defines environment variables for services.

    Example `.env.docker` template:

        .env.docker
        DB_USER=your_db_user
        DB_PASSWORD=your_db_password
        DB_PORT=5432
        DB_NAME=issuetracking
        DB_HOST=db

        STORAGE_BACKEND=postgresdb
        RUNNING_IN_DOCKER=true

        CACHE_BACKEND=redis
        REDIS_HOST=redis
        REDIS_PORT=6379
    

#### Run the Application:

# Step 1: Clone the repo
    git clone https://git.epam.com/Ivan_Ognev/go-language-global-mentoring-program.git
    cd go-language-global-mentoring-program

# Step 2: Build and start all services
    docker-compose up --build

    To stop services:

        docker compose down


#### Exposed Services:

| Service    | Port     | Description           |
| ---------- | -------- | --------------------- |
| gRPC       | `:50051` | gRPC Server           |
| REST API   | `:8080`  | HTTP via grpc-gateway |
| PostgreSQL | `:5432`  | Database              |
| Redis      | `:6379`  | Redis Cache           |

---

### Option 2: Run Locally (without Docker)

#### Requirements:

    * Go 1.21+
    * PostgreSQL and Redis installed and running locally
    * protoc compiler with:

    * `protoc-gen-go`
    * `protoc-gen-go-grpc`
    * `protoc-gen-validate`
    * `protoc-gen-grpc-gateway`

#### Local Environment Setup

    Create a `.env` file in the project root with the following content:

    .env
        DB_USER=your_db_user
        DB_PASSWORD=your_db_password
        DB_PORT=5432
        DB_NAME=your_db_name
        DB_HOST=localhost

        STORAGE_BACKEND=postgresdb
        RUNNING_IN_DOCKER=false

        CACHE_BACKEND=redis
        REDIS_HOST=localhost
        REDIS_PORT=6379


**Never commit real passwords in `.env` to version control.** Use a `.env.example` for safe sharing.

#### Run the App Locally

    # Step 1: Install dependencies
    go mod tidy

    # Step 2: Run the gRPC + HTTP server
    go run ./cmd/server

---

## Generate gRPC + REST Code from Protobuf

    Protobuf Code Generation
    To regenerate the gRPC, REST, and validation code from .proto files, run:

### Required Tools
Install:

    protoc

    protoc-gen-go

    protoc-gen-go-grpc

    protoc-gen-validate

    protoc-gen-grpc-gateway

# Sample Command

protoc \
  --proto_path=. \
  --proto_path=pkg/pb \
  --proto_path=third_party/googleapis \
  --proto_path="$GOPATH/pkg/mod/github.com/envoyproxy/protoc-gen-validate@v1.2.1" \
  --go_out=paths=source_relative:. \
  --go-grpc_out=paths=source_relative:. \
  --grpc-gateway_out=paths=source_relative,logtostderr=true:. \
  --validate_out=paths=source_relative,lang=go:. \
  pkg/pb/user/user.proto
Repeat for issue.proto, project.proto, etc.

---


