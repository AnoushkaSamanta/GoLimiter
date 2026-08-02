#!/bin/bash
echo "Starting Binary Search Load Tests"

for rps in 6000 7000 8000 9000 10000; do
  echo "Testing at $rps RPS..."
  
  # Temporarily modify the k6 script to the target RPS
  sed -i "s/rate: [0-9]*/rate: $rps/" loadtest/k6-script.js
  
  k6 run loadtest/k6-script.js > loadtest_${rps}_pool5000.txt 2>&1
  
  echo "Finished $rps RPS. Cooling down for 30s..."
  sleep 30
done

# Reset back to 5000
sed -i "s/rate: [0-9]*/rate: 5000/" loadtest/k6-script.js
echo "Binary search complete."
