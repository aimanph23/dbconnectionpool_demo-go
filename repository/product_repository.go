package repository

import (
	"github.com/example/dbconnectionpool-demo/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepository) FindAll() ([]models.Product, error) {
	var products []models.Product
	err := r.db.Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

func (r *ProductRepository) ExistsById(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Product{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *ProductRepository) FindByStockQuantityGreaterThan(quantity int) ([]models.Product, error) {
	var products []models.Product
	err := r.db.Where("stock_quantity > ?", quantity).Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindProductsUnderPrice(maxPrice float64) ([]models.Product, error) {
	var products []models.Product
	err := r.db.Where("price < ?", maxPrice).Order("price DESC").Find(&products).Error
	return products, err
}
