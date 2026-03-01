package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/evaluate", handleEvaluate)
	mux.HandleFunc("/compare", handleCompare)
	mux.HandleFunc("/simulate", handleSimulate)
	mux.HandleFunc("/healthz", handleHealthz)

	handler := corsMiddleware(mux)

	log.Println("PokerEval backend listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
