package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/shangnings/lake/internal/config"
	"github.com/shangnings/lake/internal/infrastructure/bootstrap"
	gormMysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		fatal("加载配置失败: %v", err)
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)

	var db *gorm.DB
	deadline := time.Now().Add(60 * time.Second)
	for {
		db, err = gorm.Open(gormMysql.Open(dsn), &gorm.Config{
			NamingStrategy: schema.NamingStrategy{SingularTable: true},
		})
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			fatal("等待数据库失败: %v", err)
		}
		time.Sleep(2 * time.Second)
	}

	root := os.Getenv("LAKE_BOOTSTRAP_ROOT")
	if root == "" {
		root = "."
	}
	seedData := boolEnv("LAKE_SEED_DATA", boolEnv("SEED_DATA", true))
	if err := bootstrap.Run(db, root, seedData); err != nil {
		fatal("数据库初始化失败: %v", err)
	}
	fmt.Println("数据库初始化完成")
}

func boolEnv(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func fatal(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
