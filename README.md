# EdgeGate ⚡

A lightweight, high-performance **API Gateway** for microservices, built from scratch in Go.

EdgeGate sits between clients and your backend services, providing a single entry point with built-in **rate limiting**, **caching**, and **reverse proxy routing**.

```
Client Request
      │
      ▼
┌─────────────┐
│  EdgeGate   │
│  (Gateway)  │
├─────────────┤
│ Rate Limiter│──── Redis (distributed state)
├─────────────┤
│  LRU Cache  │──── In-memory (O(1) get/set)
├─────────────┤
│ Reverse     │
│ Proxy       │
└──┬──────┬───┘
   │      │
   ▼      ▼
┌──────┐ ┌──────┐
│Users │ │Orders│
│ API  │ │ API  │
└──────┘ └──────┘
```

## Features

- **Reverse Proxy** — Route requests to backend services based on URL prefix with YAML-driven configuration
- **Token Bucket Rate Limiting** — Per-IP rate limiting with configurable requests/sec and burst capacity
- **Redis-Backed Rate Limiting** — Distributed rate limiting using Redis + Lua scripts for atomic operations; automatically falls back to in-memory if Redis is unavailable
- **LRU Cache** — In-memory Least Recently Used cache with configurable TTL to reduce redundant backend calls for GET requests
- **Middleware Pipeline** — Pluggable middleware architecture: `Client → Rate Limiter → Cache → Proxy → Backend`
- **Dockerized** — Full Docker Compose setup with multi-stage builds (~15MB final image)

## Tech Stack

- **Go** — Core gateway, concurrency with goroutines, `net/http`, `httputil.ReverseProxy`
- **Redis** — Distributed rate limit state with atomic Lua scripts
- **Docker** — Multi-stage builds, Docker Compose for orchestration

## Quick Start

### Using Docker Compose (Recommended)

```bash
docker-compose up --build
```

This starts EdgeGate, Redis, and two sample backend services.

### Running Locally

```bash
# Start Redis
redis-server --daemonize yes

# Start backend services (in separate terminals)
go run testserver/main.go 8081 user-service
go run testserver/main.go 8082 order-service

# Start EdgeGate
go run main.go
```

### Test It

```bash
# Route to user-service
curl http://localhost:8080/users/123

# Route to order-service
curl http://localhost:8080/orders/456

# Test rate limiting (burst = 20, so requests after ~20 get blocked)
for i in $(seq 1 25); do
  curl -s -o /dev/null -w "Request $i: HTTP %{http_code}\n" http://localhost:8080/users/1
done

# Test caching (second request returns X-Cache: HIT)
curl -v http://localhost:8080/users/1
curl -v http://localhost:8080/users/1
```

## Configuration

All settings are defined in `config.yaml`:

```yaml
server:
  port: 8080

services:
  - name: user-service
    prefix: /users
    target: http://localhost:8081
  - name: order-service
    prefix: /orders
    target: http://localhost:8082

rate_limit:
  requests_per_second: 10
  burst: 20

cache:
  capacity: 100
  ttl_seconds: 30

redis:
  addr: "localhost:6379"
  password: ""
  db: 0
```

## Project Structure

```
edgegate/
├── main.go                         # Entry point — wires everything together
├── config/
│   └── config.go                   # YAML config parser
├── proxy/
│   └── proxy.go                    # Reverse proxy with prefix-based routing
├── middleware/
│   ├── ratelimit.go                # In-memory Token Bucket rate limiter
│   ├── redis_ratelimit.go          # Redis-backed distributed rate limiter
│   └── cache.go                    # LRU cache with TTL
├── testserver/
│   └── main.go                     # Dummy backend for testing
├── config.yaml                     # Local configuration
├── config.docker.yaml              # Docker configuration
├── Dockerfile                      # Multi-stage build for EdgeGate
├── Dockerfile.testserver           # Multi-stage build for test backends
└── docker-compose.yml              # Full stack orchestration
```

## Architecture Decisions

| Decision | Rationale |
|---|---|
| **Token Bucket** over fixed-window counters | Allows short bursts while enforcing long-term average rate |
| **Lua scripts** for Redis rate limiting | Atomic execution prevents race conditions across multiple gateway instances |
| **Fail-open** on Redis failure | Gracefully degrades to in-memory limiter instead of rejecting all requests |
| **LRU eviction** with HashMap + Doubly Linked List | O(1) time complexity for both cache lookups and evictions |
| **Multi-stage Docker build** | Final image is ~15MB vs ~1GB with the full Go SDK |

## License

MIT
