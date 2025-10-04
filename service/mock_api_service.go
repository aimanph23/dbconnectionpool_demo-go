package service

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/example/dbconnectionpool-demo/config"
	"github.com/example/dbconnectionpool-demo/dto"
)

type MockAPIService struct {
	config     *config.Config
	httpClient *http.Client
}

func NewMockAPIService(cfg *config.Config) *MockAPIService {
	return &MockAPIService{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CallMockAPI calls Postman Echo delay API with configurable delay
func (s *MockAPIService) CallMockAPI(productID uint) string {
	apiURL := fmt.Sprintf("%s/%d", s.config.External.DelayAPIBaseURL, s.config.External.DelayAPISeconds)
	log.Printf("Calling Postman Echo API: %s for product ID: %d", apiURL, productID)
	log.Printf("Expected delay: %d seconds", s.config.External.DelayAPISeconds)

	startTime := time.Now()

	resp, err := s.httpClient.Get(apiURL)
	if err != nil {
		log.Printf("Error calling external API: %v", err)
		return fmt.Sprintf("External API Error: %v (Product %d)", err, productID)
	}
	defer resp.Body.Close()

	var echoResponse dto.PostmanEchoResponse
	if err := json.NewDecoder(resp.Body).Decode(&echoResponse); err != nil {
		log.Printf("Error decoding response: %v", err)
		echoResponse.Delay = s.config.External.DelayAPISeconds
	}

	actualDelay := time.Since(startTime).Milliseconds()
	resultMessage := fmt.Sprintf(
		"External API Response: Product %d processed successfully (took %dms, delay: %d seconds)",
		productID,
		actualDelay,
		echoResponse.Delay,
	)

	log.Printf("External API call completed. Response: %s", resultMessage)
	return resultMessage
}

// CallMockAPIWithCustomDelay calls API with custom delay (overrides configuration)
func (s *MockAPIService) CallMockAPIWithCustomDelay(productID uint, customDelaySeconds int) string {
	apiURL := fmt.Sprintf("%s/%d", s.config.External.DelayAPIBaseURL, customDelaySeconds)
	log.Printf("Calling Postman Echo API with custom delay: %d seconds for product ID: %d",
		customDelaySeconds, productID)

	startTime := time.Now()

	resp, err := s.httpClient.Get(apiURL)
	if err != nil {
		log.Printf("Error calling external API with custom delay: %v", err)
		return fmt.Sprintf("External API Error: %v", err)
	}
	defer resp.Body.Close()

	var echoResponse dto.PostmanEchoResponse
	if err := json.NewDecoder(resp.Body).Decode(&echoResponse); err != nil {
		echoResponse.Delay = customDelaySeconds
	}

	actualDelay := time.Since(startTime).Milliseconds()
	log.Printf("Custom delay API call completed. Delay: %d seconds, Actual: %dms",
		echoResponse.Delay, actualDelay)

	return fmt.Sprintf("External API Response: Product %d with custom delay (took %dms)",
		productID, actualDelay)
}

// GetConfiguredDelaySeconds returns the configured delay for testing/monitoring purposes
func (s *MockAPIService) GetConfiguredDelaySeconds() int {
	return s.config.External.DelayAPISeconds
}

// GetAPIURL returns the configured API URL for testing/monitoring purposes
func (s *MockAPIService) GetAPIURL() string {
	return s.config.External.DelayAPIBaseURL
}

// GetFullAPIURL returns the full URL with configured delay
func (s *MockAPIService) GetFullAPIURL() string {
	return fmt.Sprintf("%s/%d", s.config.External.DelayAPIBaseURL, s.config.External.DelayAPISeconds)
}
