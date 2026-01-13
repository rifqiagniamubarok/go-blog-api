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

	var impression models.Impression
	impression.PostId = posts.ID

	if err := config.DB.Create(&impression).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to record impression",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
	})

}

func GetAllPosts(c *gin.Context) {
	var posts []models.Post

	config.DB.
		Select("posts.*, COUNT(impressions.id) as impression_count").
		Joins("LEFT JOIN impressions ON impressions.post_id = posts.id AND impressions.deleted_at IS NULL").
		Group("posts.id").
		Find(&posts)

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
	})
}
