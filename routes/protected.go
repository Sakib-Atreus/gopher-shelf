package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/sakib-atreus/gopher-shelf/config"
	"github.com/sakib-atreus/gopher-shelf/controllers"
	"github.com/sakib-atreus/gopher-shelf/middleware"
)

func ProtectedRoutes(r *gin.Engine) {
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired(config.DB))

	protected.GET("/me", func(c *gin.Context) {
		u, _ := c.Get("currentUser")
		c.JSON(200, u)
	})

	admin := protected.Group("/admin")
	admin.Use(middleware.AdminOnly())
	admin.POST("/books", controllers.CreateBook(config.DB))
	admin.PUT("/books/:id", controllers.UpdateBook(config.DB))
	admin.DELETE("/books/:id", controllers.DeleteBook(config.DB))
}
