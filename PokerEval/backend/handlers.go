package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/florianakos/PokerEval/backend/poker"
)

func handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req evaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Hand) != 2 {
		jsonError(w, "hand must contain exactly 2 cards", http.StatusBadRequest)
		return
	}
	if len(req.Community) < 3 || len(req.Community) > 5 {
		jsonError(w, "community must contain 3 to 5 cards", http.StatusBadRequest)
		return
	}

	hand, err := poker.ParseCards(req.Hand)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	community, err := poker.ParseCards(req.Community)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	all := append(hand, community...)
	if poker.HasDuplicates(all) {
		jsonError(w, "duplicate cards detected", http.StatusBadRequest)
		return
	}

	result := poker.BestHand(hand, community)

	resp := evaluateResponse{
		BestHand: poker.CardsToStrings(result.Cards),
		Rank:     result.RankName,
	}
	jsonResponse(w, resp)
}

func handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req compareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Hand1) != 2 {
		jsonError(w, "hand1 must contain exactly 2 cards", http.StatusBadRequest)
		return
	}
	if len(req.Hand2) != 2 {
		jsonError(w, "hand2 must contain exactly 2 cards", http.StatusBadRequest)
		return
	}
	if len(req.Community) < 3 || len(req.Community) > 5 {
		jsonError(w, "community must contain 3 to 5 cards", http.StatusBadRequest)
		return
	}

	hand1, err := poker.ParseCards(req.Hand1)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	hand2, err := poker.ParseCards(req.Hand2)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	community, err := poker.ParseCards(req.Community)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	all := append(append(hand1, hand2...), community...)
	if poker.HasDuplicates(all) {
		jsonError(w, "duplicate cards detected", http.StatusBadRequest)
		return
	}

	r1 := poker.BestHand(hand1, community)
	r2 := poker.BestHand(hand2, community)
	cmp := poker.CompareHands(r1, r2)

	winner := 0
	if cmp > 0 {
		winner = 1
	} else if cmp < 0 {
		winner = 2
	}

	resp := compareResponse{
		Player1: playerResult{
			BestHand: poker.CardsToStrings(r1.Cards),
			Rank:     r1.RankName,
		},
		Player2: playerResult{
			BestHand: poker.CardsToStrings(r2.Cards),
			Rank:     r2.RankName,
		},
		Winner: winner,
	}
	jsonResponse(w, resp)
}

func handleSimulate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req simulateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Hand) != 2 {
		jsonError(w, "hand must contain exactly 2 cards", http.StatusBadRequest)
		return
	}
	if len(req.Community) != 0 && len(req.Community) != 3 && len(req.Community) != 4 && len(req.Community) != 5 {
		jsonError(w, "community must contain 0, 3, 4, or 5 cards", http.StatusBadRequest)
		return
	}
	if req.NumPlayers < 2 || req.NumPlayers > 10 {
		jsonError(w, "numPlayers must be between 2 and 10", http.StatusBadRequest)
		return
	}
	if req.NumSimulations < 1 || req.NumSimulations > 100000 {
		jsonError(w, "numSimulations must be between 1 and 100000", http.StatusBadRequest)
		return
	}

	hand, err := poker.ParseCards(req.Hand)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	community, err := poker.ParseCards(req.Community)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	all := append(hand, community...)
	if poker.HasDuplicates(all) {
		jsonError(w, "duplicate cards detected", http.StatusBadRequest)
		return
	}

	result := poker.Simulate(hand, community, req.NumPlayers, req.NumSimulations)

	resp := simulateResponse{
		WinProbability:  result.WinProbability,
		TieProbability:  result.TieProbability,
		LossProbability: result.LossProbability,
		Simulations:     result.Simulations,
	}
	jsonResponse(w, resp)
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
