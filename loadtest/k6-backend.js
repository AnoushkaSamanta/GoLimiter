import http from 'k6/http';
import { check } from 'k6';

export const options = {
  scenarios: {
    ramping_load: {
      executor: 'ramping-arrival-rate',
      startRate: 1000,
      timeUnit: '1s',
      preAllocatedVUs: 1000,
      maxVUs: 5000,
      stages: [
        { target: 1000, duration: '10s' }, // warm up at 1k
        { target: 5000, duration: '10s' }, // step up to 5k
        { target: 10000, duration: '10s' }, // push to 10k
      ],
    },
  },
};

export default function () {
  const port = Math.floor(Math.random() * 3) + 9001; // dummy backend ports 9001, 9002, 9003
  const res = http.get(`http://localhost:${port}/api/v1/users`);
  check(res, {
    'is status 200': (r) => r.status === 200,
  });
}
