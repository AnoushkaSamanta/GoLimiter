<div align="center">
  <h1>🚀 RateGate: Distributed API Gateway & Rate Limiter</h1>
  <p>
    A high-performance, fault-tolerant, and distributed API Gateway written in Go. 
    Implements multiple rate-limiting algorithms backed by a Redis Cluster, protected by a custom manual Circuit Breaker state machine.
  </p>
  
  [![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
  [![Redis](https://img.shields.io/badge/Redis-Cluster-DC382D?style=for-the-badge&logo=redis)](https://redis.io/)
  [![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker)](https://www.docker.com/)
  [![Prometheus](https://img.shields.io/badge/Prometheus-Metrics-E6522C?style=for-the-badge&logo=prometheus)](https://prometheus.io/)
</div>

---

## 🌟 Key Features

- **Algorithmic Flexibility:** Supports Token Bucket, Sliding Window, and Leaky Bucket algorithms via configurations.
- **True Distributed State:** Powered by `go-redis/v9` Universal Client, seamlessly supporting both Single Node and 6-Node Redis Clusters. 
- **Atomic Operations:** Guarantees atomicity via embedded Lua Scripts executed directly on Redis shards.
- **High Resiliency:** Custom manual per-shard Circuit Breaker with `FailOpen` and `FailClosed` graceful degradation policies. State transitions smoothly between `Closed`, `Open`, and `Half-Open`.
- **Deep Observability:** Exposes Prometheus RED metrics (Rate, Errors, Duration) via custom Histograms and Counters on `/metrics` (secured via Basic Auth).
- **Massive Scale:** Containerized via Docker Compose. Verified to handle ~10,000 Requests Per Second (RPS) with virtually zero dropped requests or HTTP 500 errors.

---

## 🏗️ Architecture

The system is designed for high availability and zero single points of failure. The Gateway tier is stateless, horizontally scalable, and offloads state management entirely to a sharded Redis cluster.

```text
                               +-------------------------+
                               |     Client Requests     |
                               +------------+------------+
                                            |
                                            v
                             +-----------------------------+
                             |    Docker Load Balancer     |
                             +----+-------------------+----+
                                  |                   |
               +------------------+                   +------------------+
               |                                                         |
               v                                                         v
 +-----------------------------+                           +-----------------------------+
 |     API Gateway Node 1      |                           |    API Gateway Node 2..5    |
 |-----------------------------|                           |-----------------------------|
 | 1. HTTP Router              |                           | 1. HTTP Router              |
 | 2. Rate Limiter Middleware  |                           | 2. Rate Limiter Middleware  |
 | 3. Circuit Breaker          |                           | 3. Circuit Breaker          |
 +-------------+---------------+                           +-------------+---------------+
               |                                                         |
               +---------------------------+-----------------------------+
                                           |
                                [ Check Limit (Atomic Lua) ]
                                           |
                                           v
                             +-----------------------------+
                             |   6-Node Redis Cluster      |
                             |-----------------------------|
                             |  [M1]   [M2]   [M3]         |
                             |   |      |      |           |
                             |  [S1]   [S2]   [S3]         |
                             +-------------+---------------+
                                           |
                    +----------------------+----------------------+
                    |                                             |
           [ If Allowed (200 OK) ]                       [ If Rejected (429) ]
                    |                                             |
                    v                                             v
 +-----------------------------------+             +-----------------------------+
 | Reverse Proxy -> Dummy Backend(s) |             | Immediate 429 Too Many Req  |
 +-----------------------------------+             +-----------------------------+
```

---

## 🛠️ Technology Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| **Core** | [Go (1.26)](https://golang.org) | High-concurrency backend language using goroutines. |
| **Datastore** | [Redis Cluster](https://redis.io/) | Distributed, in-memory KV store for tracking limits across nodes. |
| **Client Lib**| [go-redis/v9](https://github.com/redis/go-redis) | Robust Go client for Redis supporting Cluster mode and pipelining. |
| **Scripting** | [Lua](https://www.lua.org/) | Ensures all GET/SET limit checks execute atomically on Redis. |
| **Metrics** | [Prometheus](https://prometheus.io/) | Scrapes custom RED (Rate, Error, Duration) metrics. |
| **Deployment**| [Docker Compose](https://docs.docker.com/compose/) | Provisions the gateways, dummy backends, and full Redis cluster. |
| **Load Testing**| [k6](https://k6.io/) | Generates thousands of randomized requests to benchmark throughput. |

---

## 🧮 Rate Limiting Algorithms

1. **Token Bucket**
   - **How it works:** Tokens are added to a bucket at a fixed rate. Each request costs one token. If the bucket is empty, requests are denied.
   - **Best for:** Absorbing sudden bursts of traffic while maintaining a steady average rate.
2. **Sliding Window**
   - **How it works:** Tracks the exact timestamp of requests within a rolling time window.
   - **Best for:** Strict accuracy. Prevents the "boundary problem" found in Fixed Window algorithms, smoothing out traffic spikes seamlessly.
3. **Leaky Bucket**
   - **How it works:** Requests enter a queue (bucket) at any rate but are processed at a strictly constant rate (leaking).
   - **Best for:** Smoothing out traffic to protect fragile backend services that cannot handle bursty loads.

---

## 📊 Performance & Benchmarks

The gateway has been rigorously load-tested using **k6**, distributed uniformly across all 16,384 Redis hash slots using randomized API keys.

### Connection Pool Optimization
Tuning the Redis connection pool to **500 connections** per replica (instead of 5000) resolved connection storming and network saturation, resulting in zero 500 Internal Server Errors under heavy load.

| Metric (at 5,000 RPS) | Average | p(95) |
|-----------------------|---------|-------|
| **Allowed Latency (200 OK)** | 29.42 ms | 84.82 ms |
| **Rejected Latency (429)** | 3.83 ms | 16.99 ms |
| **Dropped Requests (500s)** | 0 (0%) | 0 (0%) |

> **Note:** Rejecting a request is roughly **10x faster** than proxying it, effectively shielding backend services from DDOS attempts.

### 10k RPS Breaking Point Test
At a target of **10,000 RPS**, the Gateway maintained perfect stability:
- **Achieved RPS:** ~9,209 RPS 
- **Failed Requests:** 0% failure rate
- Perfectly balanced CPU utilization (~33% per Redis Master Node)

### Resiliency (Chaos Testing)
Simulating a master node crash triggers the Circuit Breaker:
- **Failover Duration:** ~9.21 seconds.
- **Circuit Breaker Policy:** Gracefully tripped to `fail_open: true`, allowing critical traffic to route to the backend rather than dropping user requests while Redis elected a new master.

---

## 🚀 Quick Start

### 1. Prerequisites
- Docker & Docker Compose
- `k6` (optional, for load testing)

### 2. Configuration
Define your routes and policies in `config/config.yaml`:
```yaml
routes:
  - path: "/api/v1/users"
    backend_url: "http://dummy-backend:9001"
    identity_source: "header"
    identity_header: "X-API-Key"
    rate_limit:
      enabled: true
      algorithm: "token_bucket"
      capacity: 1
      rate: 1
      window_seconds: 1 
      fail_open: true
```

### 3. Spin up the Cluster
This will boot 5 Gateway Nodes, 6 Redis Nodes (Cluster Mode), 3 Dummy Backends, and Prometheus.
```bash
docker compose up -d --build
```

### 4. Run the Load Test (Optional)
Generate heavy traffic across the cluster to see it in action:
```bash
k6 run loadtest/k6-script.js
```

### 5. View Observability Metrics
Check the Prometheus metrics directly (Basic Auth: `admin:secret123`):
```bash
curl -s -u admin:secret123 http://localhost:8080/metrics
```

---

## 📂 Project Structure

```text
.
├── cmd/
│   └── gateway/         # Main entry point
├── config/              # YAML configuration loading
├── limiter/             # Rate Limiting algorithms and Lua scripts
├── metrics/             # Prometheus instrumentation
├── resiliency/          # Circuit Breaker implementation
├── loadtest/            # k6 load testing scripts
├── docker-compose.yml   # Infrastructure orchestration
├── BENCHMARKS.md        # Detailed performance analytics
└── README.md            # This file
```

---
*Developed by Anoushka Samanta*
