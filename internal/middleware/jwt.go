package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
)

var secret = []byte("blog-secret-change-me")

type Claims struct {
	UserID uint
	jwt.RegisteredClaims
}

// GenerateJWT 生成jwt
func GenerateJWT(userID uint) (string, error) {
	chaims := Claims{UserID: userID}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, chaims)
	return token.SignedString(secret)
}

// JWTRequired Gin 中间件：保护路由
func JWTRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"msg": "need token"})
			c.Abort()
			return
		}
		var chaims Claims
		token, err := jwt.ParseWithClaims(tokenStr, &chaims, func(t *jwt.Token) (interface{}, error) {
			return secret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"msg": "invalid token"})
			c.Abort()
			return
		}
		c.Set("UserID", chaims.UserID)
		c.Next()
	}
}

// CurrentUserID 获取当前登录用户Id
func CurrentUserID(c *gin.Context) (uint, bool) {
	sub, exist := c.Get("userID")
	if !exist {
		return 0, false
	}
	return sub.(uint), true
}
