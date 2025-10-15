package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-hello/internal/handlers"
)

func New(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	r.GET("/hello", handlers.Hello)
	r.POST("/ping", handlers.Ping)

	uh := &handlers.UsersHandler{DB: db}
	r.POST("/users", uh.Create)
	r.GET("/users", uh.List)

	return r
}
