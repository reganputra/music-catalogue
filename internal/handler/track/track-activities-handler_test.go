package track

import (
	"bytes"
	"encoding/json"
	"errors"
	tracks_activities "music-catalogue/internal/models/tracks-activities"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHandler_UpsertTrackActivity(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := NewMockService(ctrl)

	handler := &Handler{
		service: mockService,
	}

	tests := []struct {
		name               string
		mockFn             func()
		requestBody        interface{}
		userId             uint
		expectedStatusCode int
		expectError        bool
	}{
		{
			name: "success_like",
			mockFn: func() {
				isLiked := true
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "spotify123",
					IsLiked:   &isLiked,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(1), request).
					Return(nil)
			},
			requestBody: tracks_activities.TracksActivityRequest{
				SpotifyId: "spotify123",
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			userId:             1,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
		{
			name: "success_dislike",
			mockFn: func() {
				isLiked := false
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "spotify456",
					IsLiked:   &isLiked,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(2), request).
					Return(nil)
			},
			requestBody: tracks_activities.TracksActivityRequest{
				SpotifyId: "spotify456",
				IsLiked:   func() *bool { b := false; return &b }(),
			},
			userId:             2,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
		{
			name: "success_nil_like",
			mockFn: func() {
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "spotify789",
					IsLiked:   nil,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(3), request).
					Return(nil)
			},
			requestBody: tracks_activities.TracksActivityRequest{
				SpotifyId: "spotify789",
				IsLiked:   nil,
			},
			userId:             3,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
		{
			name: "invalid_json",
			mockFn: func() {
				// No mock expectation needed for JSON binding error
			},
			requestBody:        "invalid json",
			userId:             1,
			expectedStatusCode: http.StatusBadRequest,
			expectError:        true,
		},
		{
			name: "service_error",
			mockFn: func() {
				isLiked := true
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "spotify123",
					IsLiked:   &isLiked,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(1), request).
					Return(errors.New("database error"))
			},
			requestBody: tracks_activities.TracksActivityRequest{
				SpotifyId: "spotify123",
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			userId:             1,
			expectedStatusCode: http.StatusBadRequest,
			expectError:        true,
		},
		{
			name: "empty_spotify_id",
			mockFn: func() {
				isLiked := true
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "",
					IsLiked:   &isLiked,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(1), request).
					Return(nil)
			},
			requestBody: tracks_activities.TracksActivityRequest{
				SpotifyId: "",
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			userId:             1,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			gin.SetMode(gin.TestMode)
			router := gin.New()

			// Middleware to set userId in context
			router.Use(func(c *gin.Context) {
				c.Set("userId", tt.userId)
				c.Next()
			})

			router.POST("/track/activity", handler.UpsertTrackActivity)

			w := httptest.NewRecorder()

			var body *bytes.Reader
			if tt.requestBody == "invalid json" {
				body = bytes.NewReader([]byte("invalid json"))
			} else {
				val, err := json.Marshal(tt.requestBody)
				assert.NoError(t, err)
				body = bytes.NewReader(val)
			}

			req, err := http.NewRequest("POST", "/track/activity", body)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)
			assert.Equal(t, tt.expectedStatusCode, w.Code)

			if !tt.expectError {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, "Track activity updated successfully", response["message"])
			} else {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.NotNil(t, response["error"])
			}
		})
	}
}

func TestHandler_UpsertTrackActivity_EdgeCases(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := NewMockService(ctrl)

	handler := &Handler{
		service: mockService,
	}

	tests := []struct {
		name               string
		mockFn             func()
		requestBody        interface{}
		userId             uint
		expectedStatusCode int
		expectError        bool
	}{
		{
			name: "missing_spotify_id",
			mockFn: func() {
				isLiked := true
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "",
					IsLiked:   &isLiked,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(1), request).
					Return(nil)
			},
			requestBody: map[string]interface{}{
				"isLiked": true,
			},
			userId:             1,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
		{
			name: "missing_is_liked",
			mockFn: func() {
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "spotify123",
					IsLiked:   nil,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(1), request).
					Return(nil)
			},
			requestBody: map[string]interface{}{
				"spotifyId": "spotify123",
			},
			userId:             1,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
		{
			name: "zero_user_id",
			mockFn: func() {
				isLiked := true
				request := tracks_activities.TracksActivityRequest{
					SpotifyId: "spotify123",
					IsLiked:   &isLiked,
				}
				mockService.EXPECT().
					UpsertTrackActivity(gomock.Any(), uint(0), request).
					Return(nil)
			},
			requestBody: tracks_activities.TracksActivityRequest{
				SpotifyId: "spotify123",
				IsLiked:   func() *bool { b := true; return &b }(),
			},
			userId:             0,
			expectedStatusCode: http.StatusOK,
			expectError:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			gin.SetMode(gin.TestMode)
			router := gin.New()

			// Middleware to set userId in context
			router.Use(func(c *gin.Context) {
				c.Set("userId", tt.userId)
				c.Next()
			})

			router.POST("/track/activity", handler.UpsertTrackActivity)

			w := httptest.NewRecorder()

			val, err := json.Marshal(tt.requestBody)
			assert.NoError(t, err)
			body := bytes.NewReader(val)

			req, err := http.NewRequest("POST", "/track/activity", body)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)
			assert.Equal(t, tt.expectedStatusCode, w.Code)

			if !tt.expectError {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, "Track activity updated successfully", response["message"])
			} else {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.NotNil(t, response["error"])
			}
		})
	}
}
