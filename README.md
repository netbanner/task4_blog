### Blog 项目

#### 基本操作
  1. 创建项目目录blog
2. 初始化 go mode init
3. 添加依赖 
      `go get github.com/go-sql-driver/mysql    go get gorm.io/gorm gorm.io/driver/sqlite go get gorm.io/driver/mysql
   `
4. 创建项目目录结构
  ![img.png](img.png)
  备注：main.go 入口函数 ，config.go 数据库以及日志配置
   mode对象文件｜表结构，repo 数据库连接
5. 执行main.go go run ./cmd/app/main.go
生成对应的表结构
6. 添加gin ，jwt依赖
`go get -u github.com/gin-gonic/gin
   go get github.com/dgrijalva/jwt-go
   `
7. 模块处理
8. 注册验证
   curl -X POST http://localhost:8080/api/blog/register \
   -H "Content-Type: application/json" \
   -d '{"UserName":"alice","Password":"123456","Email":"12321@qq.com"}'
![img_1.png](img_1.png)
  登录验证： curl -X POST http://localhost:8080/api/blog/login \
   -H "Content-Type: application/json" \
   -d '{"UserName":"jade","Password":"123456"}'
   {"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJVc2VySUQiOjJ9.JpgfW68NTU7hEMnVbxSgnYALMRwv-oL1DM-M09aDJWw"}
9. 通过用户Id 查询文章以及评论：
   请求： curl -X GET "http://localhost:8080/api/blog/posts?userID=1" \
   -H "Content-Type: application/json"  -H "Authorization:eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJVc2VySUQiOjJ9.JpgfW68NTU7hEMnVbxSgnYALMRwv-oL1DM-M09aDJWw"
   返回：{"data":[]}                                               