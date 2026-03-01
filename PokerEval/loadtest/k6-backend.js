import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 20 },
    { duration: '30s', target: 20 },
    { duration: '10s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

const SUITS = ['H', 'D', 'C', 'S'];
const RANKS = ['2', '3', '4', '5', '6', '7', '8', '9', 'T', 'J', 'Q', 'K', 'A'];

function randomCard(exclude) {
  let card;
  do {
    const suit = SUITS[Math.floor(Math.random() * 4)];
    const rank = RANKS[Math.floor(Math.random() * 13)];
    card = suit + rank;
  } while (exclude.includes(card));
  return card;
}

function randomCards(n, exclude) {
  const cards = [];
  const used = [...exclude];
  for (let i = 0; i < n; i++) {
    const card = randomCard(used);
    cards.push(card);
    used.push(card);
  }
  return cards;
}

const headers = { 'Content-Type': 'application/json' };

export default function () {
  // Evaluate: 2 hole cards + 5 community cards
  const evalHand = randomCards(2, []);
  const evalCommunity = randomCards(5, evalHand);
  const evalRes = http.post(`${BASE_URL}/evaluate`, JSON.stringify({
    hand: evalHand,
    community: evalCommunity,
  }), { headers });
  check(evalRes, {
    'evaluate status 200': (r) => r.status === 200,
    'evaluate has rank': (r) => JSON.parse(r.body).rank !== undefined,
  });

  // Compare: 2 hands + 5 community cards
  const cmpHand1 = randomCards(2, []);
  const cmpHand2 = randomCards(2, cmpHand1);
  const cmpCommunity = randomCards(5, [...cmpHand1, ...cmpHand2]);
  const cmpRes = http.post(`${BASE_URL}/compare`, JSON.stringify({
    hand1: cmpHand1,
    hand2: cmpHand2,
    community: cmpCommunity,
  }), { headers });
  check(cmpRes, {
    'compare status 200': (r) => r.status === 200,
    'compare has winner': (r) => JSON.parse(r.body).winner !== undefined,
  });

  // Simulate: 2 hole cards, no community, 4 players, 1000 sims
  const simHand = randomCards(2, []);
  const simRes = http.post(`${BASE_URL}/simulate`, JSON.stringify({
    hand: simHand,
    community: [],
    numPlayers: 4,
    numSimulations: 1000,
  }), { headers });
  check(simRes, {
    'simulate status 200': (r) => r.status === 200,
    'simulate has winProbability': (r) => JSON.parse(r.body).winProbability !== undefined,
  });

  // Healthz
  const healthRes = http.get(`${BASE_URL}/healthz`);
  check(healthRes, {
    'healthz status 200': (r) => r.status === 200,
  });

  sleep(0.5);
}
