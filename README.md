# Distributed Rate Limiter

A high-performance, fault-tolerant, and distributed API Gateway in Go that implements multiple rate-limiting algorithms backed by Redis, protected by a custom manual Circuit Breaker state machine.

## Features

- **Algorithms:** Token Bucket, Sliding Window, Leaky Bucket.
- **Distributed State:** Powered by `go-redis/v9` Universal Client (supports both Single Node and Cluster). Atomic guarantees via Lua Scripts.
- **Resiliency:** Manual, per-shard Circuit Breaker with `FailOpen` and `FailClosed` graceful degradation policies. State transitions gracefully between `Closed`, `Open`, and `Half-Open`.
- **Observability:** Prometheus integration (`/metrics`) secured via Basic Auth, providing rich RED metrics (Rate, Errors, Duration) via custom Histograms and Counters.
- **Scale:** Containerized via Docker Compose with 5 Gateway Replicas and 3 Dummy Backend Replicas, load-tested to handle intense throughput.

## Usage

### 1. Configure the Rules
Define your routes, limits, and fallback policies in `config.yaml`. The gateway dynamically creates reverse proxies for your backends.

### 2. Start the Cluster
```bash
docker compose up -d --build
```

### 3. Load Test
Run the k6 script to blast the cluster with up to 50k RPS:
```bash
k6 run loadtest/k6-script.js
```

### 4. Monitor
Check Prometheus metrics:
```bash
curl -s -u admin:secret123 http://localhost:8080/metrics
```

## Architecture Phases

1. Core Gateway & Security Hardening
2. Redis Foundation & Token Bucket
3. Sliding Window & Leaky Bucket
4. HTTP Gateway Integration
5. Resiliency (Circuit Breaking & Failover)
6. Observability (Prometheus)
7. Distributed Deployment & Chaos Testing
