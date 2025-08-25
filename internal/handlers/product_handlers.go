package handlers

import (
	"net/http"

	"github.com/Paya-4970/API-Ecommerce/internal/models"
	"github.com/Paya-4970/API-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
)

type ProductsHandlers struct {
	service services.ProductService
}

func NewProductsHandlers(s services.ProductService) *ProductsHandlers {
	return &ProductsHandlers{service: s}
}

func (p *ProductsHandlers) List(g *gin.Context) {
	products, err := p.service.ListProduct()
	if err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	} 
	g.JSON(200, products)
}

func (p *ProductsHandlers) Create(g *gin.Context) {
	var products models.Product
	if err := g.ShouldBindJSON(&products); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	if err := p.service.CreateProduct(&products); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	g.JSON(http.StatusCreated, products)
}