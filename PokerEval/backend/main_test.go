package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	handleHealthz(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "ok" {
		t.Errorf("Expected status ok, got %s", resp["status"])
	}
}

func TestHealthzMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	w := httptest.NewRecorder()
	handleHealthz(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestEvaluateRoyalFlush(t *testing.T) {
	body := `{"hand":["HA","HK"],"community":["HQ","HJ","HT","S2","D5"]}`
	req := httptest.NewRequest(http.MethodPost, "/evaluate", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleEvaluate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp evaluateResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Rank != "Royal Flush" {
		t.Errorf("Expected Royal Flush, got %s", resp.Rank)
	}
	if len(resp.BestHand) != 5 {
		t.Errorf("Expected 5 cards, got %d", len(resp.BestHand))
	}
}

func TestEvaluateInvalidHand(t *testing.T) {
	body := `{"hand":["HA"],"community":["HQ","HJ","HT","S2","D5"]}`
	req := httptest.NewRequest(http.MethodPost, "/evaluate", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleEvaluate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestEvaluateDuplicateCards(t *testing.T) {
	body := `{"hand":["HA","HA"],"community":["HQ","HJ","HT","S2","D5"]}`
	req := httptest.NewRequest(http.MethodPost, "/evaluate", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleEvaluate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestEvaluateMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/evaluate", nil)
	w := httptest.NewRecorder()
	handleEvaluate(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestCompare(t *testing.T) {
	body := `{"hand1":["HA","HK"],"hand2":["SA","SK"],"community":["HQ","HJ","HT","S2","D5"]}`
	req := httptest.NewRequest(http.MethodPost, "/compare", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleCompare(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp compareResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Player1.Rank != "Royal Flush" {
		t.Errorf("Expected Player 1 Royal Flush, got %s", resp.Player1.Rank)
	}
	if resp.Winner != 1 {
		t.Errorf("Expected winner 1, got %d", resp.Winner)
	}
}

func TestCompareInvalidHand(t *testing.T) {
	body := `{"hand1":["HA"],"hand2":["SA","SK"],"community":["HQ","HJ","HT","S2","D5"]}`
	req := httptest.NewRequest(http.MethodPost, "/compare", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleCompare(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestSimulate(t *testing.T) {
	body := `{"hand":["HA","HK"],"community":[],"numPlayers":4,"numSimulations":100}`
	req := httptest.NewRequest(http.MethodPost, "/simulate", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleSimulate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp simulateResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Simulations != 100 {
		t.Errorf("Expected 100 simulations, got %d", resp.Simulations)
	}

	total := resp.WinProbability + resp.TieProbability + resp.LossProbability
	if total < 0.99 || total > 1.01 {
		t.Errorf("Probabilities sum to %.4f, expected ~1.0", total)
	}
}

func TestSimulateInvalidPlayers(t *testing.T) {
	body := `{"hand":["HA","HK"],"community":[],"numPlayers":1,"numSimulations":100}`
	req := httptest.NewRequest(http.MethodPost, "/simulate", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleSimulate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestSimulateInvalidCommunity(t *testing.T) {
	body := `{"hand":["HA","HK"],"community":["S2","D5"],"numPlayers":2,"numSimulations":100}`
	req := httptest.NewRequest(http.MethodPost, "/simulate", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	handleSimulate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCORSMiddleware(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealthz)
	handler := corsMiddleware(mux)

	req := httptest.NewRequest(http.MethodOptions, "/healthz", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for OPTIONS, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Missing CORS header")
	}
}
