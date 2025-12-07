# IP to Country Service

A production-grade Go service that resolves IP addresses to countries with rate limiting capabilities.

## 🚀 Features

- **Clean Architecture:** Strict separation of concerns using Handler, Service, and Repository layers.
- **Custom Rate Limiter:** High-performance, in-memory **Token Bucket** algorithm implemented as Middleware (Zero external dependencies for core logic).
- **Extensible Design:** Interface-based architecture allowing easy swapping of data sources (e.g., CSV to Redis) and rate limit strategies.
- **Production Ready:** Includes Docker multistage build, graceful error handling, and environment-based configuration.
- **Developer Experience:** Includes a `Makefile` for automation and `.env` support for local development.

## 🛠️ Tech Stack

- **Language:** Go 1.25+ (Utilizing modern features like `min/max` built-ins).
- **Configuration:** `github.com/caarlos0/env` & `github.com/joho/godotenv`.
- **Testing:** Standard library `testing` & `httptest`.

## 📂 Architecture

The project follows the Standard Go Project Layout:

- `cmd/`: Entry point and dependency injection wiring.
- `internal/`: Private application logic.
  - `handler/`: HTTP layer (parsing requests, writing responses).
  - `service/`: Business logic.
  - `repository/`: Data access layer (Data Source agnostic).
  - `middleware/`: HTTP middlewares (Rate Limiter).
- `pkg/`: Publicly usable libraries (The generic Token Bucket algorithm).

## ⚙️ Configuration

The service is configured using environment variables.
For local development, copy the example file:

```bash
cp .env.example .env
```

| Variable    | Description                      | Default |
| ----------- | -------------------------------- | ------- |
| `PORT`      | The HTTP port to listen on       | `8080`  |
| `RPS_LIMIT` | Requests Per Second limit per IP | `10`    |

## 🏃 How to Run

### Using Makefile (Recommended)

This project includes a `Makefile` to automate common tasks.

```bash
# Run tests
make test

# Build binary locally
make build

# Run locally (uses .env)
make run

# Build & Run in Docker
make run-docker
```

### Manual Execution

```bash
# 1. Install dependencies
go mod tidy

# 2. Run the server
go run cmd/server/main.go
```

## 🧪 Testing

The project includes Unit Tests for the algorithm and Integration Tests for the HTTP handlers.

```bash
go test ./... -v
```

## 🧠 Design Decisions & Trade-offs

### 1\. Rate Limiting Strategy

- **Decision:** Implemented a **Token Bucket** algorithm in-memory.
- **Why:** It allows for bursts of traffic while maintaining a steady average rate, which is superior to a fixed window counter.
- **Trade-off:** Being in-memory, the state is local to the pod. In a distributed K8s environment with multiple replicas, the effective global rate limit would be `RPS * Replicas`.
- **Future Improvement:** For strict global limiting, I would implement the `Limiter` interface using Redis (e.g., Lua scripts or sliding window).

### 2\. Identification Logic

- **Decision:** Used IP address as the client identifier.
- **Why:** The requirement specified a public API without authentication.
- **Note:** I am aware of NAT/CGNAT issues ("Noisy Neighbor"). In a real-world scenario, `X-Forwarded-For` headers must be inspected (handled in comments), and ideally, an API Key or User ID should be used.

### 3\. Dependencies

- **Decision:** Core logic (Rate Limiter) uses **Zero Dependencies**. Configuration uses reputable libraries (`env`, `godotenv`).
- **Why:** Demonstrates understanding of the Go Standard Library for complex logic, while using battle-tested libraries for boilerplate tasks like configuration parsing.

<!-- end list -->
