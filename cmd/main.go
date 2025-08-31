package main

import (
	"customer-service/src/pkg/env"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("godotenv failed: %s", err)
	}
	env.InitENV()
}
