package main

import (
	"log"
	"music-catalogue/internal/configs"
	"music-catalogue/pkg/internalsql"

	"github.com/gin-gonic/gin"
)

func main() {

	var (
		cfg *configs.Config
	)

	// Initialize config
	err := configs.Init(
		configs.WithConfigFolder([]string{"./internal/configs"}),
		configs.WithConfigFile("config"),
		configs.WithConfigType("yaml"),
	)
	if err != nil {
		log.Fatalf("Error initializing config: %v", err)
	}

	// Get the initialized config
	cfg = configs.GetConfig()
	log.Println("config:", cfg)

	db, err := internalsql.Connect(cfg.Database.DataSourceName)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	r := gin.Default()

	r.Run(cfg.Service.Port)
}
