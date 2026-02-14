package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

// --- Request/Response types ---

type EvaluateRequest struct {
	Hand      []string `json:"hand"`
	Community []string `json:"community"`
}

type EvaluateResponse struct {
	Rank      string   `json:"rank"`
	RankValue int      `json:"rank_value"`
	BestCards []string `json:"best_cards"`
}

type PlayerInput struct {
	Hand      []string `json:"hand"`
	Community []string `json:"community"`
}

type CompareRequest struct {
	Player1 PlayerInput `json:"player1"`
	Player2 PlayerInput `json:"player2"`
}

type PlayerResult struct {
	Rank      string   `json:"rank"`
	RankValue int      `json:"rank_value"`
	BestCards []string `json:"best_cards"`
}

type CompareResponse struct {
	Winner        string       `json:"winner"`
	Player1Result PlayerResult `json:"player1_result"`
	Player2Result PlayerResult `json:"player2_result"`
}

type SimulateRequest struct {
	Hand        []string `json:"hand"`
	Community   []string `json:"community"`
	NumPlayers  int      `json:"num_players"`
	Simulations int      `json:"simulations"`
}

type SimulateResponse struct {
	WinProbability  float64 `json:"win_probability"`
	TieProbability  float64 `json:"tie_probability"`
	SimulationsRun  int     `json:"simulations_run"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

// --- CORS Middleware ---

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// --- Handlers ---

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{Status: "healthy"})
}

func evaluateHandler(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	if len(req.Hand) != 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "hand must contain exactly 2 cards"})
		return
	}
	if len(req.Community) != 5 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "community must contain exactly 5 cards"})
		return
	}

	holeCards, err := ParseCards(req.Hand)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	communityCards, err := ParseCards(req.Community)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	eval := NewEvaluator()
	result := eval.EvaluateSeven(holeCards, communityCards)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(EvaluateResponse{
		Rank:      result.RankName,
		RankValue: int(result.Rank),
		BestCards: CardsToStrings(result.BestCards),
	})
}

func compareHandler(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	if len(req.Player1.Hand) != 2 || len(req.Player2.Hand) != 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "each player must have exactly 2 hole cards"})
		return
	}
	if len(req.Player1.Community) != 5 || len(req.Player2.Community) != 5 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "each player must have exactly 5 community cards"})
		return
	}

	p1Hole, err := ParseCards(req.Player1.Hand)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "player1 hand: " + err.Error()})
		return
	}
	p1Community, err := ParseCards(req.Player1.Community)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "player1 community: " + err.Error()})
		return
	}
	p2Hole, err := ParseCards(req.Player2.Hand)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "player2 hand: " + err.Error()})
		return
	}
	p2Community, err := ParseCards(req.Player2.Community)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "player2 community: " + err.Error()})
		return
	}

	eval := NewEvaluator()
	result1 := eval.EvaluateSeven(p1Hole, p1Community)
	result2 := eval.EvaluateSeven(p2Hole, p2Community)

	cmp := eval.CompareHands(result1, result2)
	var winner string
	switch {
	case cmp > 0:
		winner = "player1"
	case cmp < 0:
		winner = "player2"
	default:
		winner = "tie"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CompareResponse{
		Winner: winner,
		Player1Result: PlayerResult{
			Rank:      result1.RankName,
			RankValue: int(result1.Rank),
			BestCards: CardsToStrings(result1.BestCards),
		},
		Player2Result: PlayerResult{
			Rank:      result2.RankName,
			RankValue: int(result2.Rank),
			BestCards: CardsToStrings(result2.BestCards),
		},
	})
}

func simulateHandler(w http.ResponseWriter, r *http.Request) {
	var req SimulateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	if len(req.Hand) != 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "hand must contain exactly 2 cards"})
		return
	}
	if len(req.Community) != 0 && len(req.Community) != 3 && len(req.Community) != 4 && len(req.Community) != 5 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "community must have 0 (pre-flop), 3 (flop), 4 (turn), or 5 (river) cards"})
		return
	}
	if req.NumPlayers < 2 || req.NumPlayers > 10 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "num_players must be between 2 and 10"})
		return
	}
	if req.Simulations < 1 || req.Simulations > 100000 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "simulations must be between 1 and 100000"})
		return
	}

	holeCards, err := ParseCards(req.Hand)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	var communityCards []Card
	if len(req.Community) > 0 {
		communityCards, err = ParseCards(req.Community)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}

	sim := NewSimulator()
	result := sim.Simulate(holeCards, communityCards, req.NumPlayers, req.Simulations)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SimulateResponse{
		WinProbability:  result.WinProbability,
		TieProbability:  result.TieProbability,
		SimulationsRun:  result.SimulationsRun,
	})
}

// --- Main ---

func main() {
	r := mux.NewRouter()
	r.Use(corsMiddleware)

	r.HandleFunc("/health", healthHandler).Methods("GET")
	r.HandleFunc("/api/evaluate", evaluateHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/compare", compareHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/simulate", simulateHandler).Methods("POST", "OPTIONS")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Poker Hand Evaluator API starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
