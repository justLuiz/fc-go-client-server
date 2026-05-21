package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type QuotationBid struct {
	Bid string `json:"bid"`
}

func main() {
	requestContext, cancelRequestContext := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancelRequestContext()

	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		serverURL = "http://localhost:8080/cotacao"
	}

	httpRequest, requestCreationError := http.NewRequestWithContext(requestContext, "GET", serverURL, nil)
	if requestCreationError != nil {
		log.Fatalf("timeout or error: %v", requestCreationError)
	}

	httpClient := &http.Client{}
	serverResponse, fetchError := httpClient.Do(httpRequest)
	if fetchError != nil {
		if requestContext.Err() != nil {
			log.Fatalf("timeout: server did not respond within 300ms: %v", fetchError)
		}
		log.Fatalf("request error: %v", fetchError)
	}
	defer serverResponse.Body.Close()

	var quotationBid QuotationBid
	decodeError := json.NewDecoder(serverResponse.Body).Decode(&quotationBid)
	if decodeError != nil {
		log.Fatalf("timeout or error: %v", decodeError)
	}

	outputFile, fileCreateError := os.Create("cotacao.txt")
	if fileCreateError != nil {
		log.Fatalf("timeout or error: %v", fileCreateError)
	}
	defer outputFile.Close()

	fmt.Fprintf(outputFile, "Dólar: %s", quotationBid.Bid)

	fmt.Printf("Cotação salva: %s\n", quotationBid.Bid)
}
