package routes

import (
	"go-blog/controllers"

	"github.com/gin-gonic/gin"
)

func PublicPostRoutes(r *gin.Engine) {
	r.GET("/post", controllers.GetAllPosts)
	r.GET("/post/:slug", controllers.GetPostBySlug)
}
