package tracks

import (
	"context"
	tracksactivities "music-catalogue/internal/models/tracks-activities"
	"music-catalogue/internal/repository/spotify"
)

//go:generate mockgen -source=service.go -destination=service-mock-test.go -package=tracks
type spotifyOutbound interface {
	Search(ctx context.Context, query string, limit, offset int) (*spotify.SpotifySearchResponse, error)
	GetRecommendations(ctx context.Context, limit int, trackId string) (*spotify.SpotifyRecommendationsResponse, error)
}

type trackActivityRepository interface {
	Create(ctx context.Context, model tracksactivities.TracksActivity) error
	Update(ctx context.Context, model tracksactivities.TracksActivity) error
	Get(ctx context.Context, userId uint, spotifyId string) (*tracksactivities.TracksActivity, error)
	GetBulkSpotify(ctx context.Context, userId uint, spotifyIds []string) (map[string]tracksactivities.TracksActivity, error)
}

type Service struct {
	spotifyOutbound     spotifyOutbound
	trackActivitiesRepo trackActivityRepository
}

func NewService(spotifyOutbound spotifyOutbound, trackActivitiesRepo trackActivityRepository) *Service {
	return &Service{spotifyOutbound: spotifyOutbound, trackActivitiesRepo: trackActivitiesRepo}
}
