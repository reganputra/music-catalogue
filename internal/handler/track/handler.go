package track

import (
	"context"
	"music-catalogue/internal/middleware"
	models "music-catalogue/internal/models/spotify"
	tracks_activities "music-catalogue/internal/models/tracks-activities"

	"github.com/gin-gonic/gin"
)

//go:generate mockgen -source=handler.go -destination=handler-mock-test.go -package=track
type Service interface {
	Search(ctx context.Context, query string, pageSize, pageIndex int, userId uint) (*models.SearchResponse, error)
	UpsertTrackActivity(ctx context.Context, userId uint, request tracks_activities.TracksActivityRequest) error
	GetRecommendations(ctx context.Context, userId uint, limit int, trackId string) (*models.RecommendationsResponse, error)
}

type Handler struct {
	engine  *gin.Engine
	service Service
}

func NewHandler(engine *gin.Engine, service Service) *Handler {
	return &Handler{
		engine,
		service,
	}
}

func (h *Handler) SpotifyRoutes() {
	route := h.engine.Group("/tracks")
	route.Use(middleware.AuthMiddleware())
	route.GET("/search", h.Search)
	route.POST("/track-activities", h.UpsertTrackActivity)
	route.GET("/recommendations", h.GetRecommendations)
}
