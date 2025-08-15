package main

import (
	"log"
	"music-catalogue/internal/configs"
	userHandlers "music-catalogue/internal/handler/users"
	"music-catalogue/internal/models/users"
	userRepos "music-catalogue/internal/repository/users"
	userServices "music-catalogue/internal/service/users"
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
	err = db.AutoMigrate(&users.User{})
	if err != nil {
		log.Fatalf("Error migrating database: %v", err)
		return
	}

	r := gin.Default()

	// Initialize repository
	userRepository := userRepos.NewRepository(db)
	// Initialize service
	userSvc := userServices.NewService(cfg, userRepository)
	// Initialize handler
	userHandler := userHandlers.NewHandler(r, userSvc)

	userHandler.RegisterRoutes()

	r.Run(cfg.Service.Port)
}
