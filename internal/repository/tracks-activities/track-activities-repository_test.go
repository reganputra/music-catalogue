package tracks_activities

import (
	"context"
	"database/sql"
	tracksactivities "music-catalogue/internal/models/tracks-activities"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB() (*gorm.DB, sqlmock.Sqlmock, error) {
	db, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	return gormDB, mock, nil
}

func TestRepository_Create(t *testing.T) {
	gormDB, mock, err := setupTestDB()
	assert.NoError(t, err)
	defer func() {
		sqlDB, _ := gormDB.DB()
		sqlDB.Close()
	}()

	repo := &Repository{db: gormDB}

	isLiked := true
	model := tracksactivities.TracksActivity{
		UserId:    1,
		SpotifyId: "spotify123",
		IsLiked:   &isLiked,
		CreatedBy: "1",
		UpdatedBy: "1",
	}

	tests := []struct {
		name      string
		mockFn    func()
		model     tracksactivities.TracksActivity
		wantError bool
	}{
		{
			name: "success",
			mockFn: func() {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tracks_activities"`)).
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), model.UserId, model.SpotifyId, sqlmock.AnyArg(), model.CreatedBy, model.UpdatedBy).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				mock.ExpectCommit()
			},
			model:     model,
			wantError: false,
		},
		{
			name: "database_error",
			mockFn: func() {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tracks_activities"`)).
					WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), model.UserId, model.SpotifyId, sqlmock.AnyArg(), model.CreatedBy, model.UpdatedBy).
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			model:     model,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			err := repo.Create(context.Background(), tt.model)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_Update(t *testing.T) {
	gormDB, mock, err := setupTestDB()
	assert.NoError(t, err)
	defer func() {
		sqlDB, _ := gormDB.DB()
		sqlDB.Close()
	}()

	repo := &Repository{db: gormDB}

	isLiked := false
	model := tracksactivities.TracksActivity{
		Model:     gorm.Model{ID: 1},
		UserId:    1,
		SpotifyId: "spotify123",
		IsLiked:   &isLiked,
		CreatedBy: "1",
		UpdatedBy: "1",
	}

	tests := []struct {
		name      string
		mockFn    func()
		model     tracksactivities.TracksActivity
		wantError bool
	}{
		{
			name: "success",
			mockFn: func() {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tracks_activities" SET`)).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						model.UserId,
						model.SpotifyId,
						sqlmock.AnyArg(), // is_liked
						model.CreatedBy,
						model.UpdatedBy,
						model.ID,
					).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			model:     model,
			wantError: false,
		},
		{
			name: "database_error",
			mockFn: func() {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tracks_activities" SET`)).
					WithArgs(
						sqlmock.AnyArg(), // created_at
						sqlmock.AnyArg(), // updated_at
						sqlmock.AnyArg(), // deleted_at
						model.UserId,
						model.SpotifyId,
						sqlmock.AnyArg(), // is_liked
						model.CreatedBy,
						model.UpdatedBy,
						model.ID,
					).
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			model:     model,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			err := repo.Update(context.Background(), tt.model)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_Get(t *testing.T) {
	gormDB, mock, err := setupTestDB()
	assert.NoError(t, err)
	defer func() {
		sqlDB, _ := gormDB.DB()
		sqlDB.Close()
	}()

	repo := &Repository{db: gormDB}

	userId := uint(1)
	spotifyId := "spotify123"
	isLiked := true

	tests := []struct {
		name         string
		mockFn       func()
		userId       uint
		spotifyId    string
		wantActivity *tracksactivities.TracksActivity
		wantError    bool
	}{
		{
			name: "success",
			mockFn: func() {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "spotify_id", "is_liked", "created_by", "updated_by"}).
					AddRow(1, nil, nil, nil, userId, spotifyId, isLiked, "1", "1")
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tracks_activities" WHERE (user_id = $1 AND spotify_id = $2) AND "tracks_activities"."deleted_at" IS NULL ORDER BY "tracks_activities"."id" LIMIT $3`)).
					WithArgs(userId, spotifyId, 1).
					WillReturnRows(rows)
			},
			userId:    userId,
			spotifyId: spotifyId,
			wantActivity: &tracksactivities.TracksActivity{
				Model:     gorm.Model{ID: 1},
				UserId:    userId,
				SpotifyId: spotifyId,
				IsLiked:   &isLiked,
				CreatedBy: "1",
				UpdatedBy: "1",
			},
			wantError: false,
		},
		{
			name: "not_found",
			mockFn: func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tracks_activities" WHERE (user_id = $1 AND spotify_id = $2) AND "tracks_activities"."deleted_at" IS NULL ORDER BY "tracks_activities"."id" LIMIT $3`)).
					WithArgs(userId, spotifyId, 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			userId:       userId,
			spotifyId:    spotifyId,
			wantActivity: nil,
			wantError:    true,
		},
		{
			name: "database_error",
			mockFn: func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tracks_activities" WHERE (user_id = $1 AND spotify_id = $2) AND "tracks_activities"."deleted_at" IS NULL ORDER BY "tracks_activities"."id" LIMIT $3`)).
					WithArgs(userId, spotifyId, 1).
					WillReturnError(sql.ErrConnDone)
			},
			userId:       userId,
			spotifyId:    spotifyId,
			wantActivity: nil,
			wantError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			activity, err := repo.Get(context.Background(), tt.userId, tt.spotifyId)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, activity)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantActivity.UserId, activity.UserId)
				assert.Equal(t, tt.wantActivity.SpotifyId, activity.SpotifyId)
				assert.Equal(t, tt.wantActivity.IsLiked, activity.IsLiked)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_GetBulkSpotify(t *testing.T) {
	gormDB, mock, err := setupTestDB()
	assert.NoError(t, err)
	defer func() {
		sqlDB, _ := gormDB.DB()
		sqlDB.Close()
	}()

	repo := &Repository{db: gormDB}

	userId := uint(1)
	spotifyIds := []string{"spotify1", "spotify2"}
	isLiked1 := true
	isLiked2 := false

	tests := []struct {
		name           string
		mockFn         func()
		userId         uint
		spotifyIds     []string
		wantActivities map[string]tracksactivities.TracksActivity
		wantError      bool
	}{
		{
			name: "success",
			mockFn: func() {
				rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "spotify_id", "is_liked", "created_by", "updated_by"}).
					AddRow(1, nil, nil, nil, userId, "spotify1", isLiked1, "1", "1").
					AddRow(2, nil, nil, nil, userId, "spotify2", isLiked2, "1", "1")
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tracks_activities" WHERE user_id = $1 AND spotify_id IN ($2,$3)`)).
					WithArgs(userId, "spotify1", "spotify2").
					WillReturnRows(rows)
			},
			userId:     userId,
			spotifyIds: spotifyIds,
			wantActivities: map[string]tracksactivities.TracksActivity{
				"spotify1": {
					Model:     gorm.Model{ID: 1},
					UserId:    userId,
					SpotifyId: "spotify1",
					IsLiked:   &isLiked1,
					CreatedBy: "1",
					UpdatedBy: "1",
				},
				"spotify2": {
					Model:     gorm.Model{ID: 2},
					UserId:    userId,
					SpotifyId: "spotify2",
					IsLiked:   &isLiked2,
					CreatedBy: "1",
					UpdatedBy: "1",
				},
			},
			wantError: false,
		},
		{
			name: "database_error",
			mockFn: func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "tracks_activities" WHERE user_id = $1 AND spotify_id IN ($2,$3)`)).
					WithArgs(userId, "spotify1", "spotify2").
					WillReturnError(sql.ErrConnDone)
			},
			userId:         userId,
			spotifyIds:     spotifyIds,
			wantActivities: nil,
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			activityMap, err := repo.GetBulkSpotify(context.Background(), tt.userId, tt.spotifyIds)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, activityMap)
			} else {
				assert.NoError(t, err)
				for spotifyId, expectedActivity := range tt.wantActivities {
					actualActivity, exists := activityMap[spotifyId]
					assert.True(t, exists)
					assert.Equal(t, expectedActivity.UserId, actualActivity.UserId)
					assert.Equal(t, expectedActivity.SpotifyId, actualActivity.SpotifyId)
					assert.Equal(t, expectedActivity.IsLiked, actualActivity.IsLiked)
				}
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
