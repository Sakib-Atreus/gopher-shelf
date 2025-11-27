package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/sakib-atreus/gopher-shelf/config"
	"github.com/sakib-atreus/gopher-shelf/controllers"
)

func PublicRoutes(r *gin.Engine) {
	r.POST("/register", controllers.Register(config.DB))
	r.POST("/login", controllers.Login(config.DB))

	public := r.Group("/books")
	public.GET("/", controllers.ListBooks(config.DB))
	public.GET("/:id", controllers.GetBook(config.DB))
}
