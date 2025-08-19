package tracks

import (
	"context"
	tracks_activities "music-catalogue/internal/models/tracks-activities"
	"strconv"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

func (s *Service) UpsertTrackActivity(ctx context.Context, userId uint, request tracks_activities.TracksActivityRequest) error {

	activity, err := s.trackActivitiesRepo.Get(ctx, userId, request.SpotifyId)
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Error().Err(err).Msg("Error getting track activity")
		return err
	}

	if err == gorm.ErrRecordNotFound || activity == nil {
		err = s.trackActivitiesRepo.Create(ctx, tracks_activities.TracksActivity{
			UserId:    userId,
			SpotifyId: request.SpotifyId,
			IsLiked:   request.IsLiked,
			CreatedBy: strconv.Itoa(int(userId)),
			UpdatedBy: strconv.Itoa(int(userId)),
		})
		if err != nil {
			log.Error().Err(err).Msg("Error creating track activity")
			return err
		}
		return nil
	}
	activity.IsLiked = request.IsLiked
	err = s.trackActivitiesRepo.Update(ctx, *activity)
	if err != nil {
		log.Error().Err(err).Msg("Error updating track activity")
		return err
	}
	return nil
}
