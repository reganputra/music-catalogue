package tracks

import (
	"context"
	"music-catalogue/internal/middleware"
	models "music-catalogue/internal/models/spotify"

	"github.com/gin-gonic/gin"
)

//go:generate mockgen -source=handler.go -destination=handler-mock-test.go -package=tracks
type Service interface {
	Search(ctx context.Context, query string, pageSize, pageIndex int) (*models.SearchResponse, error)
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
}
