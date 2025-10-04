package controller

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/example/dbconnectionpool-demo/dto"
	"github.com/example/dbconnectionpool-demo/service"
	"github.com/gin-gonic/gin"
)

type ProductController struct {
	productService *service.ProductService
	mockAPIService *service.MockAPIService
}

func NewProductController(productService *service.ProductService, mockAPIService *service.MockAPIService) *ProductController {
	return &ProductController{
		productService: productService,
		mockAPIService: mockAPIService,
	}
}

// ProcessProduct handles the main endpoint: Process a product
// POST /api/products/:id/process
func (c *ProductController) ProcessProduct(ctx *gin.Context) {
	id := ctx.Param("id")
	productID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Invalid product ID: %s", id)
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid product ID"})
		return
	}

	log.Printf("Received request to process product with ID: %d", productID)

	response, err := c.productService.ProcessProduct(uint(productID))
	if err != nil {
		log.Printf("Error processing product: %v", err)
		ctx.JSON(http.StatusNotFound, dto.ProductResponse{
			Message: stringPtr(fmt.Sprintf("Error: %v", err)),
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// CreateProduct creates a new product
// POST /api/products
func (c *ProductController) CreateProduct(ctx *gin.Context) {
	var request dto.ProductRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		log.Printf("Invalid request body: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	log.Printf("Received request to create product: %s", request.Name)

	response, err := c.productService.CreateProduct(&request)
	if err != nil {
		log.Printf("Error creating product: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, response)
}

// GetAllProducts retrieves all products
// GET /api/products
func (c *ProductController) GetAllProducts(ctx *gin.Context) {
	log.Println("Received request to get all products")

	products, err := c.productService.GetAllProducts()
	if err != nil {
		log.Printf("Error getting all products: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, products)
}

// GetProductByID retrieves a product by ID with mock API call
// GET /api/products/:id
func (c *ProductController) GetProductByID(ctx *gin.Context) {
	id := ctx.Param("id")
	productID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Invalid product ID: %s", id)
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid product ID"})
		return
	}

	log.Printf("Received request to get product with ID: %d", productID)

	response, err := c.productService.GetProductByID(uint(productID))
	if err != nil {
		log.Printf("Error getting product: %v", err)
		ctx.JSON(http.StatusNotFound, dto.ProductResponse{
			Message: stringPtr(fmt.Sprintf("Error: %v", err)),
		})
		return
	}

	// Call mock API with configurable delay
	mockAPIResponse := c.mockAPIService.CallMockAPI(uint(productID))
	log.Printf("Mock API response: %s", mockAPIResponse)

	// Add mock response to the product response message
	if response.Message == nil || *response.Message == "" {
		response.Message = &mockAPIResponse
	} else {
		combinedMessage := *response.Message + " | " + mockAPIResponse
		response.Message = &combinedMessage
	}

	ctx.JSON(http.StatusOK, response)
}

// DeleteProduct deletes a product
// DELETE /api/products/:id
func (c *ProductController) DeleteProduct(ctx *gin.Context) {
	id := ctx.Param("id")
	productID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Invalid product ID: %s", id)
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid product ID"})
		return
	}

	log.Printf("Received request to delete product with ID: %d", productID)

	if err := c.productService.DeleteProduct(uint(productID)); err != nil {
		log.Printf("Error deleting product: %v", err)
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}

// Health check endpoint
// GET /api/products/health
func (c *ProductController) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Product API is running!"})
}

func stringPtr(s string) *string {
	return &s
}
