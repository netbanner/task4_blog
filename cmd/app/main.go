package main

import (
	"blog/internal/handler"
	"blog/internal/middleware"
	"blog/internal/repo"
	"github.com/gin-gonic/gin"
	"log"
)

func main() {
	repo.DBInit()
	log.Println("db connected:", repo.DB.Dialector)
	//创建表
	/*err := db.AutoMigrate(&model.User{}, &model.Post{}, &model.Comment{})
	if err != nil {
		return
	}*/
	r := gin.Default()
	//公共接口
	r.POST("/api/blog/register", handler.Register)
	r.POST("/api/blog/login", handler.Login)

	//需要登录的接口
	p := r.Group("")
	p.Use(middleware.JWTRequired())
	{
		// 根据用户id查询文章
		p.GET("/api/blog/post", handler.ListPostByUserID)
		//查询当前用户的文章
		p.GET("/api/blog/myPost", handler.ListMyPosts)
		//查询所有文章
		p.GET("/api/blog/post/list", handler.ListAllPosts)
		//根据文章id查询文章
		p.GET("api/blog/post/:id", handler.GetPost)

		//添加文章
		p.POST("/api/blog/post/create", handler.CreatePost)
		//修改文章
		p.POST("/api/blog/post/edit", handler.UpdatePost)
		//删除文章
		p.DELETE("/api/blog/post/:id", handler.DeletePost)

		//添加评论
		p.POST("/api/blog/comment/:id", handler.CreateComment)
		//支持获取某篇文章的所有评论列表
		p.GET("/api/blog/comments/:id", handler.FindCommentsByPostId)
	}
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
