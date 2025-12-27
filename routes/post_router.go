package routes

import (
	"go-blog/controllers"
	"go-blog/middlewares"

	"github.com/gin-gonic/gin"
)

func PostRoutes(r *gin.Engine) {
	post := r.Group("/posts")
	post.Use(middlewares.AuthMiddleware())

	{
		post.POST("", controllers.CreatePost)
		post.GET("", controllers.GetPosts)
		post.GET("/:id", controllers.GetPostByID)
		post.PUT("/:id", controllers.UpdatePost)
		post.DELETE("/:id", controllers.DeletePost)
	}
}
