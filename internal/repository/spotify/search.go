package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/rs/zerolog/log"
)

type SpotifySearchResponse struct {
	Tracks SpotifyTracks `json:"tracks"`
}

type SpotifyRecommendationsResponse struct {
	Tracks []SpotifyTrackObject `json:"tracks"`
}

type SpotifyTracks struct {
	Href     string               `json:"href"`
	Limit    int                  `json:"limit"`
	Next     *string              `json:"next"`
	Offset   int                  `json:"offset"`
	Total    int                  `json:"total"`
	Previous *string              `json:"previous"`
	Items    []SpotifyTrackObject `json:"items"`
}

type SpotifyTrackObject struct {
	Album    SpotifyAlbumObject    `json:"album"`
	Artists  []SpotifyArtistObject `json:"artists"`
	Explicit bool                  `json:"explicit"`
	Href     string                `json:"href"`
	Id       string                `json:"id"`
	Name     string                `json:"name"`
}

type SpotifyAlbumObject struct {
	AlbumType   string         `json:"album_type"`
	TotalTracks int            `json:"total_tracks"`
	Images      []SpotifyImage `json:"images"`
	Name        string         `json:"name"`
}

type SpotifyImage struct {
	Url string `json:"url"`
}

type SpotifyArtistObject struct {
	Href string `json:"href"`
	Name string `json:"name"`
}

func (o *Outbound) Search(ctx context.Context, query string, limit, offset int) (*SpotifySearchResponse, error) {

	params := url.Values{}
	params.Set("q", query)
	params.Set("type", "track")
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))

	basePath := "https://api.spotify.com/v1/search"
	urlPath := fmt.Sprintf("%s?%s", basePath, params.Encode())
	reqUrl, err := http.NewRequestWithContext(ctx, http.MethodGet, urlPath, nil)
	if err != nil {
		log.Error().Err(err).Msg("Error creating search request for spotify")
		return nil, err
	}

	accessToken, tokenType, err := o.GetToken()
	if err != nil {
		log.Error().Err(err).Msg("Error getting token")
		return nil, err
	}
	bearerToken := fmt.Sprintf("%s %s", tokenType, accessToken)
	reqUrl.Header.Set("Authorization", bearerToken)

	resp, err := o.client.Do(reqUrl)
	if err != nil {
		log.Error().Err(err).Msg("Error execute search request")
		return nil, err
	}
	defer resp.Body.Close()

	var search SpotifySearchResponse
	err = json.NewDecoder(resp.Body).Decode(&search)
	if err != nil {
		log.Error().Err(err).Msg("Error decoding search response")
		return nil, err
	}
	return &search, nil
}
