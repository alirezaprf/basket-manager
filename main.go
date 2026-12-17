package main

import (
	"log"
	"os"
	"shoplist/configs"
	"shoplist/db"
	"shoplist/handlers"
)

func main() {

	if len(configs.JWT_SECRET) < 32 || os.Getenv("BASKET_DATABASE_URL") == "" {
		log.Fatal("Set BASKET_DATABASE_URL and BASKET_JWT_SECRET (at least 32 bytes)")
	}
	db.Init()

	handlers.ServerStart()
}
