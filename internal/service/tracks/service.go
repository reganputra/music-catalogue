package tracks

import (
	"context"
	"music-catalogue/internal/repository/spotify"
)

//go:generate mockgen -source=service.go -destination=handler-mock-test.go -package=tracks
type spotifyOutbound interface {
	Search(ctx context.Context, query string, limit, offset int) (*spotify.SpotifySearchResponse, error)
}

type Service struct {
	spotifyOutbound spotifyOutbound
}

func NewService(spotifyOutbound spotifyOutbound) *Service {
	return &Service{spotifyOutbound}
}
