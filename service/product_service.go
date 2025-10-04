package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"time"

	"github.com/example/dbconnectionpool-demo/config"
	"github.com/example/dbconnectionpool-demo/dto"
	"github.com/example/dbconnectionpool-demo/models"
	"github.com/example/dbconnectionpool-demo/repository"
	"gorm.io/gorm"
)

type ProductService struct {
	repo       *repository.ProductRepository
	config     *config.Config
	httpClient *http.Client
}

func NewProductService(repo *repository.ProductRepository, cfg *config.Config) *ProductService {
	return &ProductService{
		repo:   repo,
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ProcessProduct - Main endpoint logic: Query database, call external API, and update based on result
func (s *ProductService) ProcessProduct(productID uint) (*dto.ProductResponse, error) {
	log.Printf("Processing product with ID: %d", productID)

	// Step 1: Query the database
	product, err := s.repo.FindByID(productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("product not found with id: %d", productID)
		}
		return nil, err
	}

	log.Printf("Found product: %s", product.Name)

	// Step 2: Call external dummy API
	apiResponse, err := s.callExternalAPI()
	if err != nil {
		log.Printf("Error calling external API: %v", err)
		// Use default response on error
		apiResponse = &dto.ExternalAPIResponse{
			Title: "Default Response - API call failed",
		}
	}

	log.Printf("External API response received: %s", apiResponse.Title)

	// Step 3: Update product based on API result
	product.ExternalAPIResponse = &apiResponse.Title

	// Business logic: Update stock quantity based on API response
	if len(apiResponse.Title) > 50 {
		product.StockQuantity += 10
		log.Println("Increased stock quantity by 10")
	} else {
		product.StockQuantity = int(math.Max(0, float64(product.StockQuantity-5)))
		log.Println("Decreased stock quantity by 5")
	}

	// Save updated product
	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	log.Println("Product updated successfully")

	message := "Product processed and updated successfully"
	return s.mapToResponse(product, &message), nil
}

// callExternalAPI calls the external dummy API
func (s *ProductService) callExternalAPI() (*dto.ExternalAPIResponse, error) {
	log.Printf("Calling external API: %s", s.config.External.URL)

	resp, err := s.httpClient.Get(s.config.External.URL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResponse dto.ExternalAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, err
	}

	return &apiResponse, nil
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(request *dto.ProductRequest) (*dto.ProductResponse, error) {
	log.Printf("Creating new product: %s", request.Name)

	product := &models.Product{
		Name:          request.Name,
		Description:   request.Description,
		Price:         request.Price,
		StockQuantity: request.StockQuantity,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}

	log.Printf("Product created with ID: %d", product.ID)

	message := "Product created successfully"
	return s.mapToResponse(product, &message), nil
}

// GetAllProducts retrieves all products
func (s *ProductService) GetAllProducts() ([]dto.ProductResponse, error) {
	log.Println("Fetching all products")

	products, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *s.mapToResponse(&product, nil)
	}

	return responses, nil
}

// GetProductByID retrieves a product by ID
func (s *ProductService) GetProductByID(id uint) (*dto.ProductResponse, error) {
	log.Printf("Fetching product with ID: %d", id)

	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("product not found with id: %d", id)
		}
		return nil, err
	}

	return s.mapToResponse(product, nil), nil
}

// DeleteProduct deletes a product
func (s *ProductService) DeleteProduct(id uint) error {
	log.Printf("Deleting product with ID: %d", id)

	exists, err := s.repo.ExistsById(id)
	if err != nil {
		return err
	}

	if !exists {
		return fmt.Errorf("product not found with id: %d", id)
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	log.Println("Product deleted successfully")
	return nil
}

// mapToResponse maps Product entity to ProductResponse DTO
func (s *ProductService) mapToResponse(product *models.Product, message *string) *dto.ProductResponse {
	return &dto.ProductResponse{
		ID:                  product.ID,
		Name:                product.Name,
		Description:         product.Description,
		Price:               product.Price,
		StockQuantity:       product.StockQuantity,
		ExternalAPIResponse: product.ExternalAPIResponse,
		LastUpdated:         product.LastUpdated,
		Message:             message,
	}
}
