import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 20 },
    { duration: '30s', target: 20 },
    { duration: '10s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<200'],
    http_req_failed: ['rate<0.01'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  const c = Math.random() * 200 - 100;
  const f = Math.random() * 400 - 100;

  const c2fRes = http.get(`${BASE_URL}/c2f?c=${c}`);
  check(c2fRes, {
    'c2f status 200': (r) => r.status === 200,
    'c2f has output': (r) => JSON.parse(r.body).output !== undefined,
  });

  const f2cRes = http.get(`${BASE_URL}/f2c?f=${f}`);
  check(f2cRes, {
    'f2c status 200': (r) => r.status === 200,
    'f2c has output': (r) => JSON.parse(r.body).output !== undefined,
  });

  const healthRes = http.get(`${BASE_URL}/healthz`);
  check(healthRes, {
    'healthz status 200': (r) => r.status === 200,
  });

  sleep(0.5);
}
