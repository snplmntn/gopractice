package phase2

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	log "github.com/sirupsen/logrus"
)

const urlTemplate = "https://openexchangerates.org/api/historical/%s.json?appp_id=%s"

// Response represents the JSON structure from Open Exchange Rates API
type Response struct {
	Disclaimer string             `json:"disclaimer"`
	License    string             `json:"license"`
	Timestamp  int64              `json:"timestamp"`
	Base       string             `json:"base"`
	Rates      map[string]float64 `json:"rates"`
}

func getExchRatesUSD(date string) map[string]float64 {
	url := fmt.Sprintf(urlTemplate, date, os.Getenv("API_KEY"))

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Failed to get response: %v", err)
		return nil
	}
	defer  resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
	}

	var data Response 
	if err := json.Unmarshal(body, &data); err != nil {
		log.Printf("Failed to unmarshal JSON: %v", err)
		return nil
	}

	return data.Rates
}