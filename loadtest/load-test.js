import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

const errorRate = new Rate('errors');
const evaluateDuration = new Trend('evaluate_duration');
const compareDuration = new Trend('compare_duration');
const simulateDuration = new Trend('simulate_duration');

export const options = {
  scenarios: {
    smoke: {
      executor: 'constant-vus',
      vus: 1,
      duration: '30s',
      startTime: '0s',
    },
    load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 50 },
        { duration: '3m', target: 50 },
        { duration: '1m', target: 0 },
      ],
      startTime: '30s',
    },
    stress: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 100 },
        { duration: '2m', target: 100 },
        { duration: '1m', target: 200 },
        { duration: '2m', target: 200 },
        { duration: '1m', target: 0 },
      ],
      startTime: '5m30s',
    },
    spike: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '10s', target: 500 },
        { duration: '1m', target: 500 },
        { duration: '10s', target: 0 },
      ],
      startTime: '12m30s',
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<500'],
    errors: ['rate<0.01'],
  },
};

const suits = ['H', 'D', 'C', 'S'];
const ranks = ['2', '3', '4', '5', '6', '7', '8', '9', 'T', 'J', 'Q', 'K', 'A'];

function randomCard(exclude) {
  let card;
  do {
    const suit = suits[Math.floor(Math.random() * suits.length)];
    const rank = ranks[Math.floor(Math.random() * ranks.length)];
    card = suit + rank;
  } while (exclude.includes(card));
  return card;
}

function randomCards(n) {
  const cards = [];
  for (let i = 0; i < n; i++) {
    cards.push(randomCard(cards));
  }
  return cards;
}

export function setup() {
  const healthRes = http.get(`${BASE_URL}/health`);
  check(healthRes, { 'health check OK': (r) => r.status === 200 });
}

export default function () {
  const r = Math.random();

  if (r < 0.4) {
    // Evaluate endpoint (40%)
    const cards = randomCards(7);
    const payload = JSON.stringify({
      hand: cards.slice(0, 2),
      community: cards.slice(2, 7),
    });

    const res = http.post(`${BASE_URL}/api/evaluate`, payload, {
      headers: { 'Content-Type': 'application/json' },
    });

    const success = check(res, {
      'evaluate status 200': (r) => r.status === 200,
      'evaluate has rank': (r) => JSON.parse(r.body).rank !== undefined,
    });
    errorRate.add(!success);
    evaluateDuration.add(res.timings.duration);

  } else if (r < 0.8) {
    // Compare endpoint (40%)
    const cards = randomCards(9);
    const community = cards.slice(0, 5);
    const payload = JSON.stringify({
      player1: { hand: cards.slice(5, 7), community: community },
      player2: { hand: cards.slice(7, 9), community: community },
    });

    const res = http.post(`${BASE_URL}/api/compare`, payload, {
      headers: { 'Content-Type': 'application/json' },
    });

    const success = check(res, {
      'compare status 200': (r) => r.status === 200,
      'compare has winner': (r) => JSON.parse(r.body).winner !== undefined,
    });
    errorRate.add(!success);
    compareDuration.add(res.timings.duration);

  } else {
    // Simulate endpoint (20%) - with small simulation count for load testing
    const cards = randomCards(7);
    const payload = JSON.stringify({
      hand: cards.slice(0, 2),
      community: cards.slice(2, 7),
      num_players: Math.floor(Math.random() * 4) + 2,
      simulations: 100,
    });

    const res = http.post(`${BASE_URL}/api/simulate`, payload, {
      headers: { 'Content-Type': 'application/json' },
    });

    const success = check(res, {
      'simulate status 200': (r) => r.status === 200,
      'simulate has probability': (r) => JSON.parse(r.body).win_probability !== undefined,
    });
    errorRate.add(!success);
    simulateDuration.add(res.timings.duration);
  }

  sleep(Math.random() * 0.3 + 0.1);
}

export function teardown() {
  console.log('Load test completed');
}
