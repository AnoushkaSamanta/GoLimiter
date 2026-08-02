#!/bin/bash
echo "Starting 10000 RPS k6 load test..."
k6 run loadtest/k6-script.js > raw_pool_10000.txt 2>&1 &
K6_PID=$!

echo "Waiting 10 seconds for load to stabilize..."
sleep 10

echo "Capturing docker stats under load..."
docker stats --no-stream > docker_stats_10000.txt

echo "Capturing Redis latency under load (10s sample)..."
docker exec rate_limiter-redis-node-1-1 timeout 10 redis-cli --latency > redis_latency_10000.txt

echo "Waiting for k6 to finish..."
wait $K6_PID

echo "Capturing Prometheus metrics for reconciliation..."
curl -s http://localhost:8080/metrics | grep gateway_rate_limit_blocked_total > prometheus_metrics_10000.txt
curl -s http://localhost:8080/metrics | grep gateway_http_requests_total >> prometheus_metrics_10000.txt
curl -s http://localhost:8080/metrics | grep gateway_redis_pool >> prometheus_metrics_10000.txt

echo "Done!"
