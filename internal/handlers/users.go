package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-hello/internal/models"
)

type UsersHandler struct{ DB *gorm.DB }

// POST /users  body: {"email":"...","password":"..."}
func (h *UsersHandler) Create(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u := models.User{Email: req.Email, Password: req.Password}
	log.Printf("[users.create] inserting email=%q", req.Email)
	if err := h.DB.Create(&u).Error; err != nil {
		log.Printf("[users.create] insert failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("[users.create] inserted seq_nbr=%d email=%q", u.SeqNbr, u.Email)
	c.JSON(http.StatusCreated, u)
}

// GET /users?email=...&password=...
func (h *UsersHandler) List(c *gin.Context) {
	email := c.Query("email")
	password := c.Query("password")

	var out []models.User
	q := h.DB.Model(&models.User{})
	if email != "" { q = q.Where("EMAIL = ?", email) }
	if password != "" { q = q.Where("PSWD = ?", password) }
	log.Printf("[users.list] filters email=%q password_set=%v", email, password != "")
	if err := q.Order("SEQ_NBR desc").Find(&out).Error; err != nil {
		log.Printf("[users.list] query failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("[users.list] returned %d rows", len(out))
	c.JSON(http.StatusOK, out)
}
