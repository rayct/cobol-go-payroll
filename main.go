package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
)

type Payroll struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Hours string `json:"hours"`
	Rate  string `json:"rate"`
	Pay   string `json:"pay"`
}

// readPayroll reads payroll CSV and returns a slice of Payroll structs
func readPayroll(filePath string) ([]Payroll, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, errors.New("payroll file not found or cannot be opened: " + filePath)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, errors.New("failed to parse payroll CSV")
	}

	var payrolls []Payroll
	for i, r := range records {
		if len(r) < 5 {
			log.Printf("Skipping malformed row %d: %v\n", i+1, r)
			continue
		}
		payrolls = append(payrolls, Payroll{
			ID:    strings.TrimSpace(r[0]),
			Name:  strings.TrimSpace(r[1]),
			Hours: strings.TrimSpace(r[2]),
			Rate:  strings.TrimSpace(r[3]),
			Pay:   strings.TrimSpace(r[4]),
		})
	}
	return payrolls, nil
}

// payrollHandler handles /payroll requests and returns JSON
func payrollHandler(filePath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payrolls, err := readPayroll(filePath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payrolls)
	}
}

func main() {
	// Use environment variable PAYROLL_FILE if set; fallback to default path
	filePath := os.Getenv("PAYROLL_FILE")
	if filePath == "" {
		filePath = "data/payroll_report.csv"
	}

	http.HandleFunc("/payroll", payrollHandler(filePath))
	log.Println("Starting server on :8080...")
	log.Printf("Using payroll file: %s\n", filePath)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
