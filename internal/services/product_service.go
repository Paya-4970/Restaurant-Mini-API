package services

import (
	"errors"

	"github.com/Paya-4970/API-Ecommerce/internal/models"
	"github.com/Paya-4970/API-Ecommerce/internal/repository"
)

type ProductService interface {
	GetProduct(id uint) (*models.Product , error)
	ListProduct() ([]models.Product, error)
	CreateProduct(product *models.Product) error
	UpdateProduct(product *models.Product) error
	DeleteProduct(id uint) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo:repo}
}

func (p *productService) GetProduct(id uint) (*models.Product , error) {
	return p.repo.FindById(id)
}

func (p *productService) ListProduct() ([]models.Product, error) {
	return p.repo.List()
}

func (p *productService) CreateProduct(product *models.Product) error {
	name := product.Name
	myProducts, _ := p.repo.List()
	for _, v := range myProducts {
		if v.Name == name {
			return errors.New("names are the same")
		}
	}
	return p.repo.Create(product)
}

func (p *productService) UpdateProduct(product *models.Product) error {
	return p.repo.Update(product)
}

func (p *productService) DeleteProduct(id uint) error {
	return p.repo.Delete(id)
}