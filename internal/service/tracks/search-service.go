package tracks

import (
	"context"
	models "music-catalogue/internal/models/spotify"
	tracks_activities "music-catalogue/internal/models/tracks-activities"
	"music-catalogue/internal/repository/spotify"

	"github.com/rs/zerolog/log"
)

func (s *Service) Search(ctx context.Context, query string, pageSize, pageIndex int, userId uint) (*models.SearchResponse, error) {
	limit := pageSize
	offset := (pageIndex - 1) * pageSize
	tracks, err := s.spotifyOutbound.Search(ctx, query, limit, offset)
	if err != nil {
		log.Error().Err(err).Msg("Error search tracks")
		return nil, err
	}

	tracksIds := make([]string, len(tracks.Tracks.Items))
	for i, item := range tracks.Tracks.Items {
		tracksIds[i] = item.Id
	}
	trackActivities, err := s.trackActivitiesRepo.GetBulkSpotify(ctx, userId, tracksIds)
	if err != nil {
		log.Error().Err(err).Msg("Error getting track activities")
		return nil, err
	}
	return modelToResponse(tracks, trackActivities), nil
}

func modelToResponse(data *spotify.SpotifySearchResponse, mapTrackActivities map[string]tracks_activities.TracksActivity) *models.SearchResponse {
	if data == nil {
		return nil
	}

	items := make([]models.SpotifyTrackObject, 0)
	for _, item := range data.Tracks.Items {

		artistNames := make([]string, len(item.Artists))
		for i, artist := range item.Artists {
			artistNames[i] = artist.Name
		}

		albumImages := make([]string, len(item.Album.Images))
		for i, image := range item.Album.Images {
			albumImages[i] = image.Url
		}

		items = append(items, models.SpotifyTrackObject{
			AlbumType:        item.Album.AlbumType,
			AlbumName:        item.Album.Name,
			AlbumTotalTracks: item.Album.TotalTracks,
			AlbumImages:      albumImages,
			ArtistsName:      artistNames,
			Explicit:         item.Explicit,
			Id:               item.Id,
			Name:             item.Name,
			IsLiked:          mapTrackActivities[item.Id].IsLiked,
		})
	}

	return &models.SearchResponse{
		Limit:  data.Tracks.Limit,
		Offset: data.Tracks.Offset,
		Items:  items,
		Total:  data.Tracks.Total,
	}
}
