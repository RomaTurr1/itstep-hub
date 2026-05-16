package main

import (
	"log"
	"os"

	"github.com/itstep-hub/backend/internal/config"
	"github.com/itstep-hub/backend/internal/handler"
	"github.com/itstep-hub/backend/internal/repository"
	"github.com/itstep-hub/backend/internal/router"
	"github.com/itstep-hub/backend/internal/seed"
	"github.com/itstep-hub/backend/internal/service"
)

func main() {
	cfg := config.Load()

	sqlRepo, err := repository.NewSQL(cfg.SQLitePath)
	if err != nil {
		log.Fatal("sql:", err)
	}

	mongoRepo, err := repository.NewMongo(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Println("mongo warning:", err)
	}
	if !mongoRepo.Enabled() {
		log.Println("MongoDB unavailable — chat will store nothing until Mongo is running")
	}

	seed.Run(sqlRepo)

	svc := service.New(sqlRepo, mongoRepo, cfg)
	h := handler.New(svc)
	r := router.Setup(cfg, h)

	log.Printf("ITSTEP Hub API on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

func init() {
	_ = os.MkdirAll("data", 0o755)
	_ = os.MkdirAll("uploads", 0o755)
}
