package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	e := echo.New()

	e.POST("/payments", processPayment)
	e.GET("/health", func(c echo.Context) error {
		log.Default().Print("Health check endpoint called")
		return c.String(http.StatusOK, "Service is healthy")
	})

	log.Println("Starting server on :8084")
	if err := e.Start(":8084"); err != nil {
		e.Logger.Fatal(err)
	}
}

type PaymentsRequest struct {
	CorrelationId string  `json:"correlationId"`
	Amount        float64 `json:"amount"`
}

func processPayment(c echo.Context) error {
	log.Default().Print("Received payment request")
	var (
		req PaymentsRequest
		err error
	)
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}
	if req.CorrelationId == "" || req.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid correlationId or amount"})
	}

	defaultPaymentProcessorURL := os.Getenv("DEFAULT_PROCESSOR_ENDPOINT")
	if defaultPaymentProcessorURL == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Default payment processor endpoint not configured"})
	}

	fallbackPaymentProcessorURL := os.Getenv("FALLBACK_PROCESSOR_ENDPOINT")
	if fallbackPaymentProcessorURL == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Fallback payment processor endpoint not configured"})
	}

	err = processPaymentService(&req, defaultPaymentProcessorURL)
	if err != nil {
		log.Printf("Error processing payment with default processor: %v", err)
		err = processPaymentService(&req, fallbackPaymentProcessorURL)
		if err != nil {
			log.Printf("Error processing payment with fallback processor: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Payment processing failed"})
		}
	}

	log.Printf("Payment processed successfully with correlationId: %s, amount: %.2f", req.CorrelationId, req.Amount)

	return c.String(http.StatusOK, "Payment processed successfully!")
}

func processPaymentService(paymentsReq *PaymentsRequest, url string) error {
	body := map[string]interface{}{
		"correlationId": paymentsReq.CorrelationId,
		"amount":        paymentsReq.Amount,
		"requestedAt":   time.Now().UTC().Format(time.RFC3339),
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return errors.Join(err, errors.New("failed to marshal request body"))
	}

	log.Default().Printf("Calling payment gateway at %s with body: %s", url, jsonBody)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return errors.Join(err, errors.New("failed to create request"))
	}

	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return errors.Join(err, errors.New("failed to call default processor endpoint"))
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.Join(errors.New("processor service endpoint returned non-200 status code"), errors.New(resp.Status))
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	log.Printf("Response body: %s", bodyBytes)
	log.Printf("Default processor endpoint called successfully: %s", url)
	return nil
}
