package tracks_activities

import (
	"context"
	tracksactivities "music-catalogue/internal/models/tracks-activities"
)

func (r *Repository) Create(ctx context.Context, model tracksactivities.TracksActivity) error {
	return r.db.Create(&model).Error
}

func (r *Repository) Update(ctx context.Context, model tracksactivities.TracksActivity) error {
	return r.db.Save(&model).Error
}

func (r *Repository) Get(ctx context.Context, userId uint, spotifyId string) (*tracksactivities.TracksActivity, error) {
	activity := tracksactivities.TracksActivity{}
	resp := r.db.Where("user_id = ? AND spotify_id = ?", userId, spotifyId).First(&activity)
	if resp.Error != nil {
		return nil, resp.Error
	}
	return &activity, nil
}

func (r *Repository) GetBulkSpotify(ctx context.Context, userId uint, spotifyIds []string) (map[string]tracksactivities.TracksActivity, error) {
	activities := make([]tracksactivities.TracksActivity, 0)
	resp := r.db.Where("user_id = ?", userId).Where("spotify_id IN ?", spotifyIds).Find(&activities)
	if resp.Error != nil {
		return nil, resp.Error
	}
	activityMap := make(map[string]tracksactivities.TracksActivity)
	for _, activity := range activities {
		activityMap[activity.SpotifyId] = activity
	}
	return activityMap, nil
}
