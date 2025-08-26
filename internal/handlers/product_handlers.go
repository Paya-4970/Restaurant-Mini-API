package handlers

import (
	"net/http"
	"strconv"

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

func (r *ProductsHandlers) Get(g *gin.Context) {
	id := g.Param("id")
	num, err := strconv.Atoi(id)

	if err != nil || num <= 0 {
		g.JSON(http.StatusBadRequest, gin.H{"error": "id can not 0 or less"})
		return
	}

	product, err := r.service.GetProduct(uint(num))
	if err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"user": "user not found"})
	}
	g.JSON(200, product)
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

func (p *ProductsHandlers) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}

	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	product.ID = uint(id)

	if err := p.service.UpdateProduct(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, product)
}

func (p *ProductsHandlers) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}
	if err := p.service.DeleteProduct(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}