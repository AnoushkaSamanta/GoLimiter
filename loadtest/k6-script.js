import http from 'k6/http';
import { check } from 'k6';
import { Trend } from 'k6/metrics';

const latency200 = new Trend('latency_200');
const latency429 = new Trend('latency_429');

export const options = {
  scenarios: {
    constant_load: {
      executor: 'constant-arrival-rate',
      rate: 10000,
      timeUnit: '1s',
      duration: '60s',
      preAllocatedVUs: 1000,
      maxVUs: 10000,
    },
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export default function () {
  const port = Math.floor(Math.random() * 5) + 8080;
  
  // Use virtual user ID and iteration to guarantee a massive spread of identities
  // This ensures the load is distributed evenly across all Redis Cluster shards.
  const identity = `user-${__VU}`;
  
  const res = http.get(`http://localhost:${port}/api/v1/users`, {
    headers: { 'X-API-Key': identity }
  });

  check(res, {
    'is status 200 or 429': (r) => r.status === 200 || r.status === 429,
  });

  if (res.status === 200) {
    latency200.add(res.timings.duration);
  } else if (res.status === 429) {
    latency429.add(res.timings.duration);
  }
}
