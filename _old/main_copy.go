package main

import (
	"encoding/csv"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Payroll struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Hours string `json:"hours"`
	Rate  string `json:"rate"`
	Pay   string `json:"pay"`
}

func readPayroll() ([]Payroll, error) {
	file, err := os.Open("data/payroll_report.csv")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var payrolls []Payroll
	for _, r := range records {
		payrolls = append(payrolls, Payroll{
			ID: r[0], Name: r[1], Hours: r[2], Rate: r[3], Pay: r[4],
		})
	}
	return payrolls, nil
}

func payrollHandler(w http.ResponseWriter, r *http.Request) {
	payrolls, err := readPayroll()
	if err != nil {
		http.Error(w, "Could not read payroll file", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payrolls)
}

func main() {
	http.HandleFunc("/payroll", payrollHandler)
	log.Println("Starting server on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
