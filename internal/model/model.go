package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	UserName  string
	Password  string
	Email     string
	PostCount int64 `gorm:"default:0"`
	Posts     []Post
}

type Post struct {
	gorm.Model
	Title     string
	Content   string
	UserID    uint
	CmtStatus string `gorm:"default:'有评论'"`
	Comments  []Comment
}

type Comment struct {
	gorm.Model
	Content string
	UserID  uint
	PostID  uint
}

// AfterCreate 钩子也放在 model 层
func (p *Post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&User{}).Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + 1")).Error
}

func (c *Comment) AfterDelete(tx *gorm.DB) error {
	var cnt int64
	tx.Model(&Comment{}).Where("post_id = ?", c.PostID).Count(&cnt)
	if cnt == 0 {
		return tx.Model(&Post{}).Where("id = ?", c.PostID).
			UpdateColumn("cmt_status", "无评论").Error
	}
	return nil
}
