# Poker Hand Evaluator - Full Stack GKE Application

Texas Hold'em poker hand evaluator with Go REST backend and Flutter web frontend, containerized and deployed to Google Kubernetes Engine.

## Architecture

```
┌─────────────────┐      ┌─────────────────┐
│  Flutter Web    │──────│   Go Backend    │
│  (Frontend)     │ REST │   (REST API)    │
│  Port: 80       │      │   Port: 8080    │
└─────────────────┘      └─────────────────┘
         │                        │
    nginx proxy /api/* ──────────┘
                    │
            ┌───────────────┐
            │   GKE Cluster │
            │   (amd64)     │
            └───────────────┘
```

## Project Structure

```
pokerHandEvaluator/
├── backend/
│   ├── main.go              # HTTP server, router, handlers
│   ├── main_test.go         # Handler tests
│   ├── card.go              # Card/Suit/Rank structs, parsing
│   ├── card_test.go         # Card tests
│   ├── deck.go              # Deck struct, shuffle, deal
│   ├── deck_test.go         # Deck tests
│   ├── hand.go              # HandRank enum, HandResult struct
│   ├── evaluator.go         # Hand evaluation logic
│   ├── evaluator_test.go    # Excel test cases (all hand types)
│   ├── simulator.go         # Monte Carlo simulation
│   ├── simulator_test.go    # Simulation tests
│   ├── Dockerfile           # Multi-stage Go build for amd64
│   └── go.mod
├── frontend/
│   ├── lib/main.dart        # Flutter app with 3 tabs
│   ├── pubspec.yaml         # Flutter dependencies
│   ├── web/                 # Flutter web config
│   ├── nginx.conf.template  # Nginx reverse proxy config
│   └── Dockerfile           # Multi-stage Flutter build for amd64
├── k8s/                     # Kubernetes manifests (incl. Ingress)
├── loadtest/                # k6 load testing scripts
├── docker-compose.yaml      # Local development
└── README.md
```

## Prerequisites

- Docker Desktop
- Google Cloud SDK (`gcloud`)
- kubectl
- k6 (for load testing): `brew install k6`

---

## Part 1: Local Development

### Run Backend Tests

```bash
cd backend
go test -v ./...
```

### Run with Docker Compose

```bash
# Build and start both services (backend + frontend)
docker-compose up --build

# Frontend:  http://localhost:80
# Backend:   http://localhost:8080
```

### Test API with curl

```bash
# Evaluate a hand
curl -X POST http://localhost:8080/api/evaluate \
  -H "Content-Type: application/json" \
  -d '{"hand": ["HA", "HK"], "community": ["HQ", "HJ", "HT", "S2", "D5"]}'

# Compare two hands
curl -X POST http://localhost:8080/api/compare \
  -H "Content-Type: application/json" \
  -d '{
    "player1": {"hand": ["SK", "CA"], "community": ["D6", "S9", "H4", "S3", "C2"]},
    "player2": {"hand": ["HA", "SQ"], "community": ["D6", "S9", "H4", "S3", "C2"]}
  }'

# Monte Carlo simulation
curl -X POST http://localhost:8080/api/simulate \
  -H "Content-Type: application/json" \
  -d '{"hand": ["HA", "HK"], "community": ["HQ", "HJ", "HT"], "num_players": 4, "simulations": 10000}'

# Health check
curl http://localhost:8080/health
```

---

## Part 2: Deploy to GKE

### Step 1: Set Up GCP Project

```bash
export PROJECT_ID=verteilte-systeme-487315
export REGION=us-central1
export ZONE=us-central1-a

gcloud auth login
gcloud config set project $PROJECT_ID

# Enable required APIs
gcloud services enable container.googleapis.com
gcloud services enable artifactregistry.googleapis.com
```

### Step 2: Create Artifact Registry Repository

```bash
gcloud artifacts repositories create poker-hand-evaluator \
  --repository-format=docker \
  --location=$REGION \
  --description="Poker Hand Evaluator Docker images"

gcloud auth configure-docker $REGION-docker.pkg.dev
```

### Step 3: Create GKE Cluster

```bash
gcloud container clusters create poker-hand-evaluator-cluster-1 \
  --zone $ZONE \
  --num-nodes 3 \
  --machine-type e2-micro \
  --disk-type pd-standard \
  --disk-size 30 \
  --enable-autoscaling \
  --min-nodes 2 \
  --max-nodes 5

gcloud container clusters get-credentials poker-hand-evaluator-cluster-1 --zone $ZONE
```

### Step 4: Build and Push Docker Images (amd64)

```bash
# Backend
docker build --platform linux/amd64 \
  -t $REGION-docker.pkg.dev/$PROJECT_ID/poker-hand-evaluator/backend:latest \
  ./backend
docker push $REGION-docker.pkg.dev/$PROJECT_ID/poker-hand-evaluator/backend:latest

# Frontend
docker build --no-cache --platform linux/amd64 \
  -t $REGION-docker.pkg.dev/$PROJECT_ID/poker-hand-evaluator/frontend:latest \
  ./frontend
docker push $REGION-docker.pkg.dev/$PROJECT_ID/poker-hand-evaluator/frontend:latest
```

### Step 5: Deploy to Kubernetes

```bash
# Apply all manifests
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/backend-deployment.yaml
kubectl apply -f k8s/backend-service.yaml
kubectl apply -f k8s/backend-hpa.yaml
kubectl apply -f k8s/frontend-deployment.yaml
kubectl apply -f k8s/frontend-service.yaml

# Deploy Ingress (routes traffic through a single IP)
kubectl apply -f k8s/ingress.yaml
```

### Step 6: Verify Deployment

```bash
# Check all pods
kubectl get pods -n poker-hand-evaluator

# Check services
kubectl get services -n poker-hand-evaluator

# Get Ingress external IP (may take 5-10 minutes)
kubectl get ingress -n poker-hand-evaluator

# Test backend via port-forward
kubectl port-forward svc/backend 8080:8080 -n poker-hand-evaluator &
curl -X POST http://localhost:8080/api/evaluate \
  -H "Content-Type: application/json" \
  -d '{"hand": ["HA", "HK"], "community": ["HQ", "HJ", "HT", "S2", "D5"]}'
```

### Step 7: Access the Application

```bash
# Via Ingress (single IP for everything)
EXTERNAL_IP=$(kubectl get ingress poker-hand-evaluator-ingress -n poker-hand-evaluator -o jsonpath='{.status.loadBalancer.ingress[0].ip}')
echo "Application URL: http://$EXTERNAL_IP"
```

The Ingress routes all traffic to the frontend (nginx), which internally proxies `/api/*` requests to the backend.

---

## Part 3: Load Testing

### Install k6

```bash
brew install k6
```

### Quick Test

```bash
cd loadtest

# Against local backend
k6 run quick-test.js

# Against GKE (port-forward backend first)
kubectl port-forward svc/backend 8080:8080 -n poker-hand-evaluator &
k6 run -e BASE_URL=http://localhost:8080 quick-test.js
```

### Full Load Test

```bash
cd loadtest

# Full load test (smoke -> load -> stress -> spike)
k6 run load-test.js

# Against GKE
kubectl port-forward svc/backend 8080:8080 -n poker-hand-evaluator &
k6 run -e BASE_URL=http://localhost:8080 load-test.js
```

### Load Test Scenarios

| Scenario | VUs | Duration | Description |
|----------|-----|----------|-------------|
| Smoke | 1 | 30s | Verify system works |
| Load | 0 -> 50 | 5min | Ramp to normal load |
| Stress | 100 -> 200 | 7min | Push beyond capacity |
| Spike | 0 -> 500 | 1.5min | Sudden burst |

### Monitor During Load Test

```bash
# Watch pod scaling (HPA)
kubectl get hpa -n poker-hand-evaluator -w

# Watch pod status
kubectl get pods -n poker-hand-evaluator -w

# Check resource usage
kubectl top pods -n poker-hand-evaluator
```

---

## Part 4: Monitoring & Scaling

### View Logs

```bash
kubectl logs -l app=backend -n poker-hand-evaluator --tail=100 -f
kubectl logs -l app=frontend -n poker-hand-evaluator --tail=100 -f
```

---

## Part 5: Cleanup

```bash
# Delete all Kubernetes resources
kubectl delete namespace poker-hand-evaluator

# Delete the cluster
gcloud container clusters delete poker-hand-evaluator-cluster-1 --zone $ZONE

# Delete container images
gcloud artifacts docker images delete $REGION-docker.pkg.dev/$PROJECT_ID/poker-hand-evaluator/backend:latest --delete-tags
gcloud artifacts docker images delete $REGION-docker.pkg.dev/$PROJECT_ID/poker-hand-evaluator/frontend:latest --delete-tags

# Delete repository
gcloud artifacts repositories delete poker-hand-evaluator --location=$REGION
```

---

## API Reference

### POST /api/evaluate

Evaluate the best 5-card hand from 2 hole cards + 5 community cards.

**Request:**
```json
{
  "hand": ["HA", "HK"],
  "community": ["HQ", "HJ", "HT", "S2", "D5"]
}
```

**Response:**
```json
{
  "rank": "Royal Flush",
  "rank_value": 1,
  "best_cards": ["HA", "HK", "HQ", "HJ", "HT"]
}
```

### POST /api/compare

Compare two players' hands and determine the winner.

**Request:**
```json
{
  "player1": {
    "hand": ["SK", "CA"],
    "community": ["D6", "S9", "H4", "S3", "C2"]
  },
  "player2": {
    "hand": ["HA", "SQ"],
    "community": ["D6", "S9", "H4", "S3", "C2"]
  }
}
```

**Response:**
```json
{
  "winner": "player1",
  "player1_result": {
    "rank": "High Card",
    "rank_value": 10,
    "best_cards": ["CA", "SK", "S9", "D6", "H4"]
  },
  "player2_result": {
    "rank": "High Card",
    "rank_value": 10,
    "best_cards": ["HA", "SQ", "S9", "D6", "H4"]
  }
}
```

### POST /api/simulate

Run a Monte Carlo simulation to estimate win probability.

**Request:**
```json
{
  "hand": ["HA", "HK"],
  "community": ["HQ", "HJ", "HT"],
  "num_players": 4,
  "simulations": 10000
}
```

**Response:**
```json
{
  "win_probability": 0.95,
  "tie_probability": 0.03,
  "simulations_run": 10000
}
```

### GET /health

**Response:**
```json
{"status": "healthy"}
```

---

## Card Notation

Cards are 2-character strings: **Suit + Rank**

| Suits | Ranks |
|-------|-------|
| H = Hearts | 2-9 = Number cards |
| D = Diamonds | T = Ten |
| C = Clubs | J = Jack |
| S = Spades | Q = Queen |
| | K = King |
| | A = Ace |

**Examples:** `HA` = Heart Ace, `CT` = Club Ten, `S7` = Spade 7, `DK` = Diamond King

---

## Hand Rankings (1 = Best)

| Rank | Hand | Description |
|------|------|-------------|
| 1 | Royal Flush | A-K-Q-J-10 same suit |
| 2 | Straight Flush | 5 consecutive same suit |
| 3 | Four of a Kind | 4 cards same rank |
| 4 | Full House | 3 of a kind + pair |
| 5 | Flush | 5 cards same suit |
| 6 | Straight | 5 consecutive cards |
| 7 | Three of a Kind | 3 cards same rank |
| 8 | Two Pair | 2 different pairs |
| 9 | One Pair | 2 cards same rank |
| 10 | High Card | No matching cards |
