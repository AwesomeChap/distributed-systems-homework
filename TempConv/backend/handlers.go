package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type conversionResponse struct {
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
}

func handleC2F(w http.ResponseWriter, r *http.Request) {
	cStr := r.URL.Query().Get("c")
	if cStr == "" {
		http.Error(w, `{"error":"missing query parameter 'c'"}`, http.StatusBadRequest)
		return
	}
	c, err := strconv.ParseFloat(cStr, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid number for 'c'"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(conversionResponse{Input: c, Output: celsiusToFahrenheit(c)})
}

func handleF2C(w http.ResponseWriter, r *http.Request) {
	fStr := r.URL.Query().Get("f")
	if fStr == "" {
		http.Error(w, `{"error":"missing query parameter 'f'"}`, http.StatusBadRequest)
		return
	}
	f, err := strconv.ParseFloat(fStr, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid number for 'f'"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(conversionResponse{Input: f, Output: fahrenheitToCelsius(f)})
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `{"status":"ok"}`)
}
