import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export const options = {
  vus: 10,
  duration: '30s',
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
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

export default function () {
  const endpoint = Math.random() < 0.5 ? 'evaluate' : 'compare';

  if (endpoint === 'evaluate') {
    const cards = randomCards(7);
    const payload = JSON.stringify({
      hand: cards.slice(0, 2),
      community: cards.slice(2, 7),
    });

    const res = http.post(`${BASE_URL}/api/evaluate`, payload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(res, {
      'evaluate status 200': (r) => r.status === 200,
      'evaluate has rank': (r) => JSON.parse(r.body).rank !== undefined,
    });
  } else {
    const cards = randomCards(9);
    const community = cards.slice(0, 5);
    const payload = JSON.stringify({
      player1: { hand: cards.slice(5, 7), community: community },
      player2: { hand: cards.slice(7, 9), community: community },
    });

    const res = http.post(`${BASE_URL}/api/compare`, payload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(res, {
      'compare status 200': (r) => r.status === 200,
      'compare has winner': (r) => JSON.parse(r.body).winner !== undefined,
    });
  }

  sleep(Math.random() * 0.3 + 0.1);
}
