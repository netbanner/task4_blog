package service

import (
	"blog/internal/middleware"
	"blog/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Register 注册
func Register(db *gorm.DB, username, password, email string) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return db.Debug().Create(&model.User{UserName: username, Password: string(hash), Email: email}).Error
}

// Login 登录
func Login(db *gorm.DB, username, password string) (string, error) {
	var u model.User
	err := db.Where("user_name = ? ", username).First(&u).Error
	if err != nil {
		return "", err
	}
	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		return "", err
	}

	return middleware.GenerateJWT(u.ID)
}
