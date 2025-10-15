package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"log"
)

// GET /hello?test=...
func Hello(c *gin.Context) {
	test := c.Query("test") // non-required
	log.Printf("[hello] test=%q", test)
	c.JSON(http.StatusOK, gin.H{"route":"hello","test": test})
}

// POST /ping  body: {"test":"..."} (required)
func Ping(c *gin.Context) {
	var req struct{ Test string `json:"test" binding:"required"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"missing or invalid 'test' field"})
		return
	}
	log.Printf("[ping] test=%q", req.Test)
	c.JSON(http.StatusOK, gin.H{"route":"ping","test": req.Test})
}
