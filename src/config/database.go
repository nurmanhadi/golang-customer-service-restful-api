package config

import (
	"customer-service/src/pkg/env"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

func NewDatabase() *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Jakarta", env.DB.Host, env.DB.Username, env.DB.Password, env.DB.Name, env.DB.Port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		log.Fatalf("database connection error: %s", err)
	}
	pool, err := db.DB()
	if err != nil {
		log.Fatalf("database pool error: %s", err)
	}
	pool.SetMaxIdleConns(env.DB.Pool.MaxidleConns)
	pool.SetMaxOpenConns(env.DB.Pool.MaxOpenConns)
	pool.SetConnMaxIdleTime(time.Duration(env.DB.Pool.MaxIdleTime) * time.Minute)
	pool.SetConnMaxLifetime(time.Duration(env.DB.Pool.MaxLifetime) * time.Minute)
	return db
}
