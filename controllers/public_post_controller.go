package controllers

import (
	"go-blog/config"
	"go-blog/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetPostBySlug(c *gin.Context) {
	slug := c.Param("slug")
	var posts models.Post

	if err := config.DB.Where("slug = ?", slug).First(&posts).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	var Impression models.Impression
	Impression.PostId = posts.ID

	if err := config.DB.Create(&Impression).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to record impression",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
	})

}
