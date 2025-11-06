package repo

import (
	"blog/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

var DB *gorm.DB

func DBInit() {
	dsn := config.DSN()
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{

		//Logger: logger.Default.LogMode(logger.Info),
		// 2. 全局表名复数禁用（可选）
		/*NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 表名用单数：user / post / comment
		},*/
		//3. 跳过默认事务（可选，提升批量性能）
		SkipDefaultTransaction: true,
		// 4. 慢 SQL 阈值（可选）
		// 1. 打印 SQL 日志
		Logger: logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Second, // 慢于 1s 的 SQL 被记录
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: true,
			},
		),
	})
	if err != nil {
		panic("connect db failed: " + err.Error())
	}

}

func DBInstance() *gorm.DB {
	return DB
}
