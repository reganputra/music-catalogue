package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"music-catalogue/internal/configs"
	httpPkg "music-catalogue/pkg/http"
	"net/http"
	"reflect"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
)

func TestOutbound_Search(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type args struct {
		query  string
		limit  int
		offset int
	}

	type fields struct {
		client      httpPkg.HttpClient
		accessToken string
		tokenType   string
		expiresAt   time.Time
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *SpotifySearchResponse
		wantErr bool
		mockFn  func(mockClient *httpPkg.MockHttpClient)
	}{
		{
			name: "successful search",
			fields: fields{
				accessToken: "valid_token",
				tokenType:   "Bearer",
				expiresAt:   time.Now().Add(time.Hour),
			},
			args: args{
				query:  "test query",
				limit:  10,
				offset: 0,
			},
			want: &SpotifySearchResponse{
				Tracks: SpotifyTracks{
					Href:   "https://api.spotify.com/v1/search?query=test+query&type=track&offset=0&limit=10",
					Limit:  10,
					Offset: 0,
					Total:  1,
					Items: []SpotifyTrackObject{
						{
							Id:   "test_track_id",
							Name: "Test Track",
							Album: SpotifyAlbumObject{
								Name:        "Test Album",
								AlbumType:   "album",
								TotalTracks: 12,
								Images: []SpotifyImage{
									{Url: "https://example.com/image.jpg"},
								},
							},
							Artists: []SpotifyArtistObject{
								{
									Name: "Test Artist",
									Href: "https://api.spotify.com/v1/artists/test_artist_id",
								},
							},
							Explicit: false,
							Href:     "https://api.spotify.com/v1/tracks/test_track_id",
						},
					},
				},
			},
			wantErr: false,
			mockFn: func(mockClient *httpPkg.MockHttpClient) {
				response := &SpotifySearchResponse{
					Tracks: SpotifyTracks{
						Href:   "https://api.spotify.com/v1/search?query=test+query&type=track&offset=0&limit=10",
						Limit:  10,
						Offset: 0,
						Total:  1,
						Items: []SpotifyTrackObject{
							{
								Id:   "test_track_id",
								Name: "Test Track",
								Album: SpotifyAlbumObject{
									Name:        "Test Album",
									AlbumType:   "album",
									TotalTracks: 12,
									Images: []SpotifyImage{
										{Url: "https://example.com/image.jpg"},
									},
								},
								Artists: []SpotifyArtistObject{
									{
										Name: "Test Artist",
										Href: "https://api.spotify.com/v1/artists/test_artist_id",
									},
								},
								Explicit: false,
								Href:     "https://api.spotify.com/v1/tracks/test_track_id",
							},
						},
					},
				}
				responseBody, _ := json.Marshal(response)
				resp := &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(bytes.NewReader(responseBody)),
				}
				mockClient.EXPECT().Do(gomock.Any()).Return(resp, nil)
			},
		},
		{
			name: "http client error",
			fields: fields{
				accessToken: "valid_token",
				tokenType:   "Bearer",
				expiresAt:   time.Now().Add(time.Hour),
			},
			args: args{
				query:  "test query",
				limit:  10,
				offset: 0,
			},
			want:    nil,
			wantErr: true,
			mockFn: func(mockClient *httpPkg.MockHttpClient) {
				mockClient.EXPECT().Do(gomock.Any()).Return(nil, errors.New("network error"))
			},
		},
		{
			name: "invalid json response",
			fields: fields{
				accessToken: "valid_token",
				tokenType:   "Bearer",
				expiresAt:   time.Now().Add(time.Hour),
			},
			args: args{
				query:  "test query",
				limit:  10,
				offset: 0,
			},
			want:    nil,
			wantErr: true,
			mockFn: func(mockClient *httpPkg.MockHttpClient) {
				resp := &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(bytes.NewReader([]byte("invalid json"))),
				}
				mockClient.EXPECT().Do(gomock.Any()).Return(resp, nil)
			},
		},
		{
			name: "empty token requires token generation",
			fields: fields{
				accessToken: "",
				tokenType:   "",
				expiresAt:   time.Time{},
			},
			args: args{
				query:  "test query",
				limit:  10,
				offset: 0,
			},
			want:    nil,
			wantErr: true,
			mockFn: func(mockClient *httpPkg.MockHttpClient) {
				// First call for token generation
				mockClient.EXPECT().Do(gomock.Any()).Return(nil, errors.New("token generation failed"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := httpPkg.NewMockHttpClient(ctrl)
			tt.mockFn(mockClient)

			o := &Outbound{
				cfg: &configs.Config{
					SpotifyConfig: configs.SpotifyConfig{
						ClientID:     "test_client_id",
						ClientSecret: "test_client_secret",
					},
				},
				client:      mockClient,
				AccessToken: tt.fields.accessToken,
				TokenType:   tt.fields.tokenType,
				ExpiresAt:   tt.fields.expiresAt,
			}

			got, err := o.Search(context.Background(), tt.args.query, tt.args.limit, tt.args.offset)
			if (err != nil) != tt.wantErr {
				t.Errorf("Search() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Search() got = %v, want %v", got, tt.want)
			}
		})
	}
}
