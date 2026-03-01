package main

type evaluateRequest struct {
	Hand      []string `json:"hand"`
	Community []string `json:"community"`
}

type evaluateResponse struct {
	BestHand []string `json:"bestHand"`
	Rank     string   `json:"rank"`
}

type compareRequest struct {
	Hand1     []string `json:"hand1"`
	Hand2     []string `json:"hand2"`
	Community []string `json:"community"`
}

type playerResult struct {
	BestHand []string `json:"bestHand"`
	Rank     string   `json:"rank"`
}

type compareResponse struct {
	Player1 playerResult `json:"player1"`
	Player2 playerResult `json:"player2"`
	Winner  int          `json:"winner"`
}

type simulateRequest struct {
	Hand           []string `json:"hand"`
	Community      []string `json:"community"`
	NumPlayers     int      `json:"numPlayers"`
	NumSimulations int      `json:"numSimulations"`
}

type simulateResponse struct {
	WinProbability  float64 `json:"winProbability"`
	TieProbability  float64 `json:"tieProbability"`
	LossProbability float64 `json:"lossProbability"`
	Simulations     int     `json:"simulations"`
}
