package service

import (
	"blog/internal/model"
	"errors"
	"gorm.io/gorm"
)

// CreatePost 添加文章
func CreatePost(db *gorm.DB, title string, content string, userId uint) error {

	return db.Create(&model.Post{Title: title, Content: content, UserID: userId}).Error
}

// UpdatePost 修改文章
func UpdatePost(db *gorm.DB, title string, content string, id, userId uint) error {
	var post model.Post
	db.First(&post, id)
	if post.UserID != userId {
		return errors.New("不是当前用户文章不能修改")
	}

	return db.Model(&model.Post{}).Where("id = ?", id).Updates(&model.Post{Title: title, Content: content}).Error
}
