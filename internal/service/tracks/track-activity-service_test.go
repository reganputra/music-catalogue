package tracks

import (
	"context"
	"errors"
	tracks_activities "music-catalogue/internal/models/tracks-activities"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func TestService_UpsertTrackActivity(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTrackActivityRepo := NewMocktrackActivityRepository(ctrl)
	mockSpotifyOutbound := NewMockspotifyOutbound(ctrl)

	service := &Service{
		spotifyOutbound:     mockSpotifyOutbound,
		trackActivitiesRepo: mockTrackActivityRepo,
	}

	userId := uint(1)
	spotifyId := "spotify123"

	tests := []struct {
		name      string
		mockFn    func()
		userId    uint
		request   tracks_activities.TracksActivityRequest
		wantError bool
	}{
		{
			name: "create_new_like",
			mockFn: func() {
				isLiked := true

				// Mock Get returning ErrRecordNotFound (activity doesn't exist)
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(nil, gorm.ErrRecordNotFound)

				// Mock Create for new activity
				expectedActivity := tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   &isLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}
				mockTrackActivityRepo.EXPECT().
					Create(gomock.Any(), expectedActivity).
					Return(nil)
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			wantError: false,
		},
		{
			name: "create_new_dislike",
			mockFn: func() {
				isLiked := false

				// Mock Get returning ErrRecordNotFound (activity doesn't exist)
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(nil, gorm.ErrRecordNotFound)

				// Mock Create for new activity
				expectedActivity := tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   &isLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}
				mockTrackActivityRepo.EXPECT().
					Create(gomock.Any(), expectedActivity).
					Return(nil)
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := false; return &b }(),
			},
			wantError: false,
		},
		{
			name: "update_existing_activity",
			mockFn: func() {
				oldIsLiked := true
				newIsLiked := false

				existingActivity := &tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   &oldIsLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}

				// Mock Get returning existing activity
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(existingActivity, nil)

				// Mock Update with new IsLiked value
				updatedActivity := *existingActivity
				updatedActivity.IsLiked = &newIsLiked
				mockTrackActivityRepo.EXPECT().
					Update(gomock.Any(), updatedActivity).
					Return(nil)
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := false; return &b }(),
			},
			wantError: false,
		},
		{
			name: "get_error_not_record_not_found",
			mockFn: func() {
				// Mock Get returning a different error
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(nil, errors.New("database connection error"))
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			wantError: true,
		},
		{
			name: "create_error",
			mockFn: func() {
				isLiked := true

				// Mock Get returning ErrRecordNotFound
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(nil, gorm.ErrRecordNotFound)

				// Mock Create returning error
				expectedActivity := tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   &isLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}
				mockTrackActivityRepo.EXPECT().
					Create(gomock.Any(), expectedActivity).
					Return(errors.New("create failed"))
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			wantError: true,
		},
		{
			name: "update_error",
			mockFn: func() {
				oldIsLiked := true
				newIsLiked := false

				existingActivity := &tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   &oldIsLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}

				// Mock Get returning existing activity
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(existingActivity, nil)

				// Mock Update returning error
				updatedActivity := *existingActivity
				updatedActivity.IsLiked = &newIsLiked
				mockTrackActivityRepo.EXPECT().
					Update(gomock.Any(), updatedActivity).
					Return(errors.New("update failed"))
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := false; return &b }(),
			},
			wantError: true,
		},
		{
			name: "nil_activity_after_get_success",
			mockFn: func() {
				isLiked := true

				// Mock Get returning nil activity but no error
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(nil, nil)

				// Should create new activity
				expectedActivity := tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   &isLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}
				mockTrackActivityRepo.EXPECT().
					Create(gomock.Any(), expectedActivity).
					Return(nil)
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			err := service.UpsertTrackActivity(context.Background(), tt.userId, tt.request)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_UpsertTrackActivity_EdgeCases(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTrackActivityRepo := NewMocktrackActivityRepository(ctrl)
	mockSpotifyOutbound := NewMockspotifyOutbound(ctrl)

	service := &Service{
		spotifyOutbound:     mockSpotifyOutbound,
		trackActivitiesRepo: mockTrackActivityRepo,
	}

	userId := uint(1)
	spotifyId := "spotify123"

	tests := []struct {
		name      string
		mockFn    func()
		userId    uint
		request   tracks_activities.TracksActivityRequest
		wantError bool
	}{
		{
			name: "nil_is_liked_value",
			mockFn: func() {
				// Mock Get returning ErrRecordNotFound
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, spotifyId).
					Return(nil, gorm.ErrRecordNotFound)

				// Mock Create with nil IsLiked
				expectedActivity := tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: spotifyId,
					IsLiked:   nil,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}
				mockTrackActivityRepo.EXPECT().
					Create(gomock.Any(), expectedActivity).
					Return(nil)
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: spotifyId,
				IsLiked:   nil,
			},
			wantError: false,
		},
		{
			name: "empty_spotify_id",
			mockFn: func() {
				// Mock Get with empty spotifyId
				mockTrackActivityRepo.EXPECT().
					Get(gomock.Any(), userId, "").
					Return(nil, gorm.ErrRecordNotFound)

				// Mock Create with empty spotifyId
				isLiked := true
				expectedActivity := tracks_activities.TracksActivity{
					UserId:    userId,
					SpotifyId: "",
					IsLiked:   &isLiked,
					CreatedBy: strconv.Itoa(int(userId)),
					UpdatedBy: strconv.Itoa(int(userId)),
				}
				mockTrackActivityRepo.EXPECT().
					Create(gomock.Any(), expectedActivity).
					Return(nil)
			},
			userId: userId,
			request: tracks_activities.TracksActivityRequest{
				SpotifyId: "",
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			err := service.UpsertTrackActivity(context.Background(), tt.userId, tt.request)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
