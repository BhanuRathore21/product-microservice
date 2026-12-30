package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

// Product represents a product listing in the Global Retail Platform catalog.
type Product struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	Category     string  `json:"category"`
	Availability *bool   `json:"availability"`
	Region       string  `json:"region"`
}

// ProductStore provides thread-safe in-memory storage.
type ProductStore struct {
	mu       sync.RWMutex
	products map[int]Product
	nextID   int
}

func NewProductStore() *ProductStore {
	return &ProductStore{
		products: make(map[int]Product),
		nextID:   101,
	}
}

func validateProduct(p Product) []string {
	var errs []string
	if p.Name == "" {
		errs = append(errs, "name is required")
	}
	if p.Price <= 0 {
		errs = append(errs, "price must be a positive number")
	}
	if p.Category == "" {
		errs = append(errs, "category is required")
	}
	if p.Availability == nil {
		errs = append(errs, "availability is required")
	}
	if p.Region == "" {
		errs = append(errs, "region is required")
	}
	return errs
}

func main() {
	store := NewProductStore()
	router := gin.Default()

	// GET /products - Retrieve all products
	router.GET("/products", func(c *gin.Context) {
		store.mu.RLock()
		defer store.mu.RUnlock()

		list := make([]Product, 0, len(store.products))
		for _, p := range store.products {
			list = append(list, p)
		}
		c.JSON(http.StatusOK, list)
	})

	// GET /products/:id - Retrieve a specific product
	router.GET("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
			return
		}

		store.mu.RLock()
		p, exists := store.products[id]
		store.mu.RUnlock()

		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		c.JSON(http.StatusOK, p)
	})

	// POST /products - Create a new product
	router.POST("/products", func(c *gin.Context) {
		var req Product
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request payload",
				"details": []string{err.Error()},
			})
			return
		}

		if errs := validateProduct(req); len(errs) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request payload",
				"details": errs,
			})
			return
		}

		store.mu.Lock()
		if req.ID == 0 {
			req.ID = store.nextID
			store.nextID++
		} else if req.ID >= store.nextID {
			store.nextID = req.ID + 1
		}
		store.products[req.ID] = req
		store.mu.Unlock()

		c.JSON(http.StatusCreated, req)
	})

	// PUT /products/:id - Update product details
	router.PUT("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
			return
		}

		var req Product
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request payload",
				"details": []string{err.Error()},
			})
			return
		}

		if errs := validateProduct(req); len(errs) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request payload",
				"details": errs,
			})
			return
		}

		store.mu.Lock()
		defer store.mu.Unlock()

		if _, exists := store.products[id]; !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}

		req.ID = id
		store.products[id] = req
		c.JSON(http.StatusOK, req)
	})

	// DELETE /products/:id - Remove a specific product
	router.DELETE("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
			return
		}

		store.mu.Lock()
		defer store.mu.Unlock()

		if _, exists := store.products[id]; !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}

		delete(store.products, id)
		c.Status(http.StatusNoContent)
	})

	router.Run(":8000")
}
