package handler

import (
	"blog/internal/middleware"
	"blog/internal/model"
	"blog/internal/repo"
	"blog/internal/service"
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

// ListPostByUserID 通过用户id查询文章以及评论
func ListPostByUserID(c *gin.Context) {
	userID := c.Query("userID")
	var posts []model.Post
	repo.DB.Preload("Comments").Where("user_id = ?", userID).Find(&posts)
	c.JSON(http.StatusOK, gin.H{"data": posts})
}

// ListMyPosts GET /api/blog/posts   查询当前登录用户文章
func ListMyPosts(c *gin.Context) {
	uid, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "未登录"})
		return
	}
	var posts []model.Post
	repo.DB.Preload("Comments").Where("user_id = ?", uid).Find(&posts)
	c.JSON(http.StatusOK, gin.H{"data": posts})
}

// ListAllPosts 查询所有文章
func ListAllPosts(c *gin.Context) {
	_, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "未登录"})
		return
	}
	var posts []model.Post
	repo.DB.Find(&posts)
	c.JSON(http.StatusOK, gin.H{"data": posts})
}

// GetPost 根据文章id查询文章
func GetPost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "无效ID"})
		return
	}
	var post model.Post
	if err = repo.DB.Preload("Comments").First(&post, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"msg": "文章不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": post})
}

// CreatePost 添加文章
func CreatePost(c *gin.Context) {
	uid, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "未登录"})
		return
	}
	type Post struct {
		Title, Content string
	}
	var post Post
	if c.ShouldBindJSON(&post) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "添加文章参数错误"})
		return
	}
	err := service.CreatePost(repo.DB, post.Title, post.Content, uid)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "添加文章失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "添加文章成功"})
}

// UpdatePost 修改文章
func UpdatePost(c *gin.Context) {
	uid, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "未登录"})
		return
	}
	type Post struct {
		ID             uint
		Title, Content string
	}
	var post Post
	if c.ShouldBindJSON(&post) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "修改文章参数错误"})
		return
	}
	err := service.UpdatePost(repo.DB, post.Title, post.Content, post.ID, uid)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "修改文章失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "修改文章成功"})
}

// DeletePost 删除文章
func DeletePost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "无效ID"})
		return
	}
	uid, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "未登录"})
		return
	}
	var post model.Post
	if err = repo.DB.First(&post, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"msg": "文章不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "查询失败"})
		return
	}

	if post.UserID != uid {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "只有文章的作者才能删除自己的文章"})
		return
	}
	repo.DB.Delete(&model.Post{}, id)
	c.JSON(http.StatusOK, gin.H{"msg": "删除文章成功"})
}

// CreateComment  添加文章评论
func CreateComment(c *gin.Context) {
	type Comment struct {
		PostID  uint
		Content string
	}
	var comment Comment
	if c.ShouldBindJSON(&comment) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "添加文章评论参数错误"})
		return
	}

	uid, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "未登录"})
		return
	}
	var post model.Post
	err := repo.DB.First(&post, comment.PostID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"msg": "文章不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "查询失败"})
		return
	}

	repo.DB.Create(&model.Comment{UserID: uid, Content: comment.Content, PostID: post.ID})
}

// FindCommentsByPostId 查询某文章评论
func FindCommentsByPostId(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "无效ID"})
		return
	}
	var comments model.Comment
	repo.DB.Where("post_id = ?", id).Find(&comments)
}
