package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

type ExchangeRateResult struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

type BidResponse struct {
	Bid string `json:"bid"`
}

var database *sql.DB

func initializeDatabase() error {
	var openError error
	database, openError = sql.Open("sqlite", "./quotations.db")
	if openError != nil {
		return openError
	}

	database.SetMaxOpenConns(1)

	_, execError := database.Exec(`CREATE TABLE IF NOT EXISTS quotations (id TEXT PRIMARY KEY, bid TEXT NOT NULL, created_at DATETIME)`)
	if execError != nil {
		return execError
	}

	return nil
}

func quotationHandler(responseWriter http.ResponseWriter, request *http.Request) {
	apiContext, cancelApiContext := context.WithTimeout(request.Context(), 200*time.Millisecond)
	defer cancelApiContext()

	awesomeAPIURL := os.Getenv("AWESOME_API_URL")
	if awesomeAPIURL == "" {
		awesomeAPIURL = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	}

	httpRequest, requestCreationError := http.NewRequestWithContext(apiContext, "GET", awesomeAPIURL, nil)
	if requestCreationError != nil {
		fmt.Fprintf(log.Writer(), "API timeout or error: %v\n", requestCreationError)
		responseWriter.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(responseWriter).Encode(map[string]string{"error": requestCreationError.Error()})
		return
	}

	httpClient := &http.Client{}
	quotationResponse, fetchError := httpClient.Do(httpRequest)
	if fetchError != nil {
		fmt.Fprintf(log.Writer(), "API timeout or error: %v\n", fetchError)
		responseWriter.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(responseWriter).Encode(map[string]string{"error": fetchError.Error()})
		return
	}
	defer quotationResponse.Body.Close()

	var exchangeRateResult ExchangeRateResult
	decodeError := json.NewDecoder(quotationResponse.Body).Decode(&exchangeRateResult)
	if decodeError != nil {
		fmt.Fprintf(log.Writer(), "API timeout or error: %v\n", decodeError)
		responseWriter.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(responseWriter).Encode(map[string]string{"error": decodeError.Error()})
		return
	}

	bidValue := exchangeRateResult.USDBRL.Bid

	dbContext, cancelDbContext := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancelDbContext()

	quotationID := fmt.Sprintf("%d", time.Now().UnixNano())
	_, insertError := database.ExecContext(dbContext, "INSERT INTO quotations (id, bid, created_at) VALUES (?, ?, ?)", quotationID, bidValue, time.Now())
	if insertError != nil {
		fmt.Fprintf(log.Writer(), "DB timeout or error: %v\n", insertError)
	}

	responseWriter.Header().Set("Content-Type", "application/json")
	json.NewEncoder(responseWriter).Encode(BidResponse{Bid: bidValue})
}

func main() {
	initializationError := initializeDatabase()
	if initializationError != nil {
		log.Fatal(initializationError)
	}

	serverAddr := os.Getenv("SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = ":8080"
	}

	http.HandleFunc("/cotacao", quotationHandler)
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}
