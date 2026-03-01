package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		name     string
		celsius  float64
		expected float64
	}{
		{"freezing point", 0, 32},
		{"boiling point", 100, 212},
		{"body temp", 37, 98.6},
		{"negative", -40, -40},
		{"absolute zero", -273.15, -459.67},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := celsiusToFahrenheit(tt.celsius)
			if math.Abs(got-tt.expected) > 0.01 {
				t.Errorf("celsiusToFahrenheit(%v) = %v, want %v", tt.celsius, got, tt.expected)
			}
		})
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	tests := []struct {
		name       string
		fahrenheit float64
		expected   float64
	}{
		{"freezing point", 32, 0},
		{"boiling point", 212, 100},
		{"body temp", 98.6, 37},
		{"negative", -40, -40},
		{"absolute zero", -459.67, -273.15},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fahrenheitToCelsius(tt.fahrenheit)
			if math.Abs(got-tt.expected) > 0.01 {
				t.Errorf("fahrenheitToCelsius(%v) = %v, want %v", tt.fahrenheit, got, tt.expected)
			}
		})
	}
}

func TestHandleC2F(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantOutput *float64
	}{
		{"valid", "/c2f?c=0", http.StatusOK, float64Ptr(32)},
		{"missing param", "/c2f", http.StatusBadRequest, nil},
		{"invalid param", "/c2f?c=abc", http.StatusBadRequest, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.query, nil)
			w := httptest.NewRecorder()
			handleC2F(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantOutput != nil {
				var resp conversionResponse
				json.NewDecoder(w.Body).Decode(&resp)
				if math.Abs(resp.Output-*tt.wantOutput) > 0.01 {
					t.Errorf("output = %v, want %v", resp.Output, *tt.wantOutput)
				}
			}
		})
	}
}

func TestHandleF2C(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantOutput *float64
	}{
		{"valid", "/f2c?f=212", http.StatusOK, float64Ptr(100)},
		{"missing param", "/f2c", http.StatusBadRequest, nil},
		{"invalid param", "/f2c?f=abc", http.StatusBadRequest, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.query, nil)
			w := httptest.NewRecorder()
			handleF2C(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantOutput != nil {
				var resp conversionResponse
				json.NewDecoder(w.Body).Decode(&resp)
				if math.Abs(resp.Output-*tt.wantOutput) > 0.01 {
					t.Errorf("output = %v, want %v", resp.Output, *tt.wantOutput)
				}
			}
		})
	}
}

func TestHandleHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	handleHealthz(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func float64Ptr(f float64) *float64 {
	return &f
}
