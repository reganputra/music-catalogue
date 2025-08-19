package main

import (
	"log"
	"music-catalogue/internal/configs"
	tracksHandler "music-catalogue/internal/handler/track"
	userHandlers "music-catalogue/internal/handler/users"
	tracksactivities "music-catalogue/internal/models/tracks-activities"
	"music-catalogue/internal/models/users"
	spotifyRepo "music-catalogue/internal/repository/spotify"
	tracksActivitiesRepo "music-catalogue/internal/repository/tracks-activities"
	userRepos "music-catalogue/internal/repository/users"
	tracksService "music-catalogue/internal/service/tracks"
	userServices "music-catalogue/internal/service/users"
	"music-catalogue/pkg/http"
	"music-catalogue/pkg/internalsql"
	nethttp "net/http"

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
	err = db.AutoMigrate(&tracksactivities.TracksActivity{})
	if err != nil {
		log.Fatalf("Error migrating database: %v", err)
		return
	}

	r := gin.Default()

	// Initialize repository
	userRepository := userRepos.NewRepository(db)
	httpClient := http.NewClient(&nethttp.Client{})
	spotifyBoundRepository := spotifyRepo.NewOutbound(cfg, httpClient)
	tracksActivitiesRepository := tracksActivitiesRepo.NewRepository(db)
	// Initialize service
	userSvc := userServices.NewService(cfg, userRepository)
	tracksSvc := tracksService.NewService(spotifyBoundRepository, tracksActivitiesRepository)
	// Initialize handler
	userHandler := userHandlers.NewHandler(r, userSvc)
	tracksHand := tracksHandler.NewHandler(r, tracksSvc)

	userHandler.RegisterRoutes()
	tracksHand.SpotifyRoutes()

	r.Run(cfg.Service.Port)
}
