package handler

import (
	"blog/internal/repo"
	"blog/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Register(c *gin.Context) {
	//注册参数
	type Req struct {
		UserName, Password, Email string
	}
	var req Req
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "参数错误"})
		return
	}
	err := service.Register(repo.DB, req.UserName, req.Password, req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "用户已经存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "注册成功"})
}

func Login(c *gin.Context) {
	type Login struct {
		UserName, Password string
	}
	var login Login
	if c.ShouldBindJSON(&login) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "登录用户参数错误"})
		return
	}
	token, err := service.Login(repo.DB, login.UserName, login.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "用户名或密码错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}
