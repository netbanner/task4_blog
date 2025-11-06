package config

import (
	"fmt"
	"os"
)

// DSN 读取环境变量
func DSN() string {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "127.0.0.1:3306"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "root"
	}
	password := os.Getenv("DB_PASS")
	if password == "" {
		password = "530626kl"
	}
	name := os.Getenv("DB_NAME")
	if name == "" {
		name = "blog"
	}
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, name)
}
