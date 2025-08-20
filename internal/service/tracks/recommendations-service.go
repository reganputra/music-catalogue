package tracks

import (
	"context"
	models "music-catalogue/internal/models/spotify"
	tracks_activities "music-catalogue/internal/models/tracks-activities"
	"music-catalogue/internal/repository/spotify"

	"github.com/rs/zerolog/log"
)

func (s *Service) GetRecommendations(ctx context.Context, userId uint, limit int, trackId string) (*models.RecommendationsResponse, error) {
	// Get recommendations from Spotify API
	spotifyResp, err := s.spotifyOutbound.GetRecommendations(ctx, limit, trackId)
	if err != nil {
		log.Error().Err(err).Msg("failed to get recommendations")
		return nil, err
	}

	// Extract track IDs from the response
	tracksIds := make([]string, len(spotifyResp.Tracks))
	for i, item := range spotifyResp.Tracks {
		tracksIds[i] = item.Id
	}

	// Get track activities for the user
	trackActivities, err := s.trackActivitiesRepo.GetBulkSpotify(ctx, userId, tracksIds)
	if err != nil {
		log.Error().Err(err).Msg("Error getting track activities")
		return nil, err
	}

	// Convert Spotify response to model
	return ConvertToRecommendationResponse(spotifyResp, trackActivities)
}

// ConvertToRecommendationResponse converts Spotify API response to our internal model
func ConvertToRecommendationResponse(data *spotify.SpotifyRecommendationsResponse, mapTrackActivities map[string]tracks_activities.TracksActivity) (*models.RecommendationsResponse, error) {
	if data == nil {
		return nil, nil
	}

	items := make([]models.SpotifyTrackObject, 0, len(data.Tracks))
	for _, item := range data.Tracks {
		// Extract artist names
		artistNames := make([]string, len(item.Artists))
		for i, artist := range item.Artists {
			artistNames[i] = artist.Name
		}

		// Extract album images
		albumImages := make([]string, len(item.Album.Images))
		for i, image := range item.Album.Images {
			albumImages[i] = image.Url
		}

		// Create SpotifyTrackObject with all fields
		trackObj := models.SpotifyTrackObject{
			AlbumType:        item.Album.AlbumType,
			AlbumName:        item.Album.Name,
			AlbumTotalTracks: item.Album.TotalTracks,
			AlbumImages:      albumImages,
			ArtistsName:      artistNames,
			Explicit:         item.Explicit,
			Id:               item.Id,
			Name:             item.Name,
		}

		// Safely check if the track exists in the activities map before accessing IsLiked
		if activity, exists := mapTrackActivities[item.Id]; exists {
			trackObj.IsLiked = activity.IsLiked
		}

		items = append(items, trackObj)
	}

	return &models.RecommendationsResponse{
		Items: items,
	}, nil
}
