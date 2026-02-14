package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func setupRouter() *mux.Router {
	r := mux.NewRouter()
	r.Use(corsMiddleware)
	r.HandleFunc("/health", healthHandler).Methods("GET")
	r.HandleFunc("/api/evaluate", evaluateHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/compare", compareHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/simulate", simulateHandler).Methods("POST", "OPTIONS")
	return r
}

func TestHealthEndpoint(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("health endpoint returned status %d, want 200", w.Code)
	}

	var resp HealthResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Status != "healthy" {
		t.Errorf("health status = %q, want %q", resp.Status, "healthy")
	}
}

func TestEvaluateEndpoint_RoyalFlush(t *testing.T) {
	r := setupRouter()
	body := `{"hand": ["HA", "HK"], "community": ["HQ", "HJ", "HT", "S2", "D5"]}`
	req := httptest.NewRequest("POST", "/api/evaluate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("evaluate endpoint returned status %d, want 200", w.Code)
	}

	var resp EvaluateResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Rank != "Royal Flush" {
		t.Errorf("rank = %q, want %q", resp.Rank, "Royal Flush")
	}
	if resp.RankValue != 1 {
		t.Errorf("rank_value = %d, want 1", resp.RankValue)
	}
}

func TestEvaluateEndpoint_InvalidJSON(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("POST", "/api/evaluate", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestEvaluateEndpoint_WrongHandSize(t *testing.T) {
	r := setupRouter()
	body := `{"hand": ["HA"], "community": ["HQ", "HJ", "HT", "S2", "D5"]}`
	req := httptest.NewRequest("POST", "/api/evaluate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestEvaluateEndpoint_InvalidCard(t *testing.T) {
	r := setupRouter()
	body := `{"hand": ["XX", "HK"], "community": ["HQ", "HJ", "HT", "S2", "D5"]}`
	req := httptest.NewRequest("POST", "/api/evaluate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestCompareEndpoint_Player1Wins(t *testing.T) {
	r := setupRouter()
	body := `{
		"player1": {"hand": ["SK", "CA"], "community": ["D6", "S9", "H4", "S3", "C2"]},
		"player2": {"hand": ["HA", "SQ"], "community": ["D6", "S9", "H4", "S3", "C2"]}
	}`
	req := httptest.NewRequest("POST", "/api/compare", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("compare endpoint returned status %d, want 200", w.Code)
	}

	var resp CompareResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Winner != "player1" {
		t.Errorf("winner = %q, want %q", resp.Winner, "player1")
	}
}

func TestCompareEndpoint_Tie(t *testing.T) {
	r := setupRouter()
	body := `{
		"player1": {"hand": ["SK", "CA"], "community": ["D6", "S9", "H4", "S3", "C2"]},
		"player2": {"hand": ["HA", "CK"], "community": ["D6", "S9", "H4", "S3", "C2"]}
	}`
	req := httptest.NewRequest("POST", "/api/compare", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("compare endpoint returned status %d, want 200", w.Code)
	}

	var resp CompareResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Winner != "tie" {
		t.Errorf("winner = %q, want %q", resp.Winner, "tie")
	}
}

func TestSimulateEndpoint(t *testing.T) {
	r := setupRouter()
	body := `{"hand": ["HA", "HK"], "community": ["HQ", "HJ", "HT"], "num_players": 4, "simulations": 100}`
	req := httptest.NewRequest("POST", "/api/simulate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("simulate endpoint returned status %d, want 200", w.Code)
	}

	var resp SimulateResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.SimulationsRun != 100 {
		t.Errorf("simulations_run = %d, want 100", resp.SimulationsRun)
	}
	if resp.WinProbability < 0 || resp.WinProbability > 1 {
		t.Errorf("win_probability = %f, out of range", resp.WinProbability)
	}
}

func TestSimulateEndpoint_NoCommunity(t *testing.T) {
	r := setupRouter()
	body := `{"hand": ["HA", "SA"], "community": [], "num_players": 2, "simulations": 50}`
	req := httptest.NewRequest("POST", "/api/simulate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("simulate endpoint returned status %d, want 200", w.Code)
	}
}

func TestSimulateEndpoint_InvalidCommunityCount(t *testing.T) {
	r := setupRouter()
	// 2 community cards is invalid (must be 0, 3, 4, or 5)
	body := `{"hand": ["HA", "SA"], "community": ["D6", "S9"], "num_players": 2, "simulations": 50}`
	req := httptest.NewRequest("POST", "/api/simulate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for 2 community cards, got %d", w.Code)
	}
}

func TestSimulateEndpoint_FlopCommunity(t *testing.T) {
	r := setupRouter()
	// 3 community cards (flop) is valid
	body := `{"hand": ["HA", "SA"], "community": ["D6", "S9", "H4"], "num_players": 2, "simulations": 50}`
	req := httptest.NewRequest("POST", "/api/simulate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 for flop (3 cards), got %d", w.Code)
	}
}

func TestSimulateEndpoint_InvalidPlayers(t *testing.T) {
	r := setupRouter()
	body := `{"hand": ["HA", "SA"], "community": [], "num_players": 1, "simulations": 50}`
	req := httptest.NewRequest("POST", "/api/simulate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for 1 player, got %d", w.Code)
	}
}

func TestCORS_Headers(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("OPTIONS", "/api/evaluate", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("CORS Allow-Origin header not set")
	}
	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("CORS Allow-Methods header not set")
	}
}
