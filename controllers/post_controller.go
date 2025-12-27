package controllers

import (
	"go-blog/config"
	"go-blog/models"
	"go-blog/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreatePost(c *gin.Context) {
	var input struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	post := models.Post{
		Title:   input.Title,
		Slug:    utils.Slugify(input.Title),
		Content: input.Content,
		UserID:  userID,
	}

	data := config.DB.Where("slug = ?", post.Slug).First(&models.Post{})

	if data.RowsAffected > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Post with the same title already exists"})
		return
	}

	config.DB.Create(&post)

	c.JSON(http.StatusCreated, gin.H{"data": post})
}

func GetPosts(c *gin.Context) {
	userID := c.GetUint("user_id")
	var posts []models.Post
	config.DB.Where("user_id = ?", userID).Find(&posts)

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
	})
}

func GetPostByID(c *gin.Context) {
	var post models.Post
	id := c.Param("id")
	userID := c.GetUint("user_id")

	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": post,
	})
}

func UpdatePost(c *gin.Context) {
	var post models.Post
	id := c.Param("id")

	if err := config.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	var input models.Post
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.Title = input.Title
	post.Slug = utils.Slugify(input.Title)
	post.Content = input.Content

	checkData := config.DB.Where("slug = ? AND id != ?", post.Slug, post.ID).First(&models.Post{})

	if checkData.RowsAffected > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Post with the same title already exists"})
		return
	}

	config.DB.Save(&post)

	c.JSON(http.StatusOK, gin.H{
		"data": post,
	})
}

func DeletePost(c *gin.Context) {
	var post models.Post
	id := c.Param("id")

	if err := config.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	config.DB.Delete(&post)

	c.JSON(http.StatusOK, gin.H{
		"message": "Post deleted",
	})
}
