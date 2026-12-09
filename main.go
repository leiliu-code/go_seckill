package main

import (
	"fmt"  // 格式化输入输出
	"os"   // 操作系统交互库
	"time" // 时间包

	"github.com/gin-gonic/gin" // web框架gin
	"gorm.io/driver/mysql"     // gorm的MySQL驱动包
	"gorm.io/gorm"             // ORM(关系对象映射)库
)

func main() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", // 注册data source name数据源名称
		"dev",                // DB_USER
		os.Getenv("DB_PASS"), // 从环境里面提取数据库使用密码
		"127.0.0.1",          // DB_HOST
		"3306",               // DB_PORT
		"seckill")            // DB_NAME

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{TranslateError: true}) // 通过注册的dsn连接mysql数据库，
	// 配置信息TranslateError: true是把数据库的错误信息包装成gorm自己的错误信息，方便使用error.IS
	if err != nil {
		panic(fmt.Errorf("connect mysql: %w", err))
	} //有错误，崩溃报错
	repo := NewProductRepo(db)                  // 注入依赖，repo依赖db
	service := NewOrderService(repo)            // 注入依赖，service依赖repo
	handler := NewProductHandler(repo, service) // 注入依赖，handler依赖repo和service

	// 配置连接池
	sqlDB, err := db.DB() // gorm.DB 只是壳，底层是 database/sql 的 *sql.DB
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxOpenConns(50)           // 同时最多 50 个连接，超出排队
	sqlDB.SetMaxIdleConns(20)           // 空闲池留 20 个，避免反复建连
	sqlDB.SetConnMaxLifetime(time.Hour) // 单连接最长活 1 小时

	r := gin.Default()                            // 创建一个gin的默认实例，引擎engine，自带日志和恢复中间件
	r.GET("/api/v1/products", handler.List)       // 路由，获取商品信息
	r.GET("/api/v1/products/:id", handler.Get)    // 路由，获取请求的单个商品信息
	r.POST("/api/v1/orders", handler.CreateOrder) // 路由，下单并支付

	err = r.Run(":8080") // 在8080端口上面运行这个程序
	if err != nil {
		panic(fmt.Errorf("run server: %w", err))
	}
}
