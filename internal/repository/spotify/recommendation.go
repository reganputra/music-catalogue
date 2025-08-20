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

func (o *Outbound) GetRecommendations(ctx context.Context, limit int, trackId string) (*SpotifyRecommendationsResponse, error) {

	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))
	// Try without market parameter first, or use US market which has broader availability
	params.Set("market", "ID")
	params.Set("seed_tracks", trackId)

	basePath := "https://api.spotify.com/v1/recommendations"
	urlPath := fmt.Sprintf("%s?%s", basePath, params.Encode())

	// Log the request URL for debugging
	log.Info().
		Str("url", urlPath).
		Str("track_id", trackId).
		Int("limit", limit).
		Msg("Making Spotify recommendations request")

	reqUrl, err := http.NewRequestWithContext(ctx, http.MethodGet, urlPath, nil)
	if err != nil {
		log.Error().Err(err).Msg("Error creating recommendations request for spotify")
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
		log.Error().Err(err).Msg("Error execute recommendations request")
		return nil, err
	}
	defer resp.Body.Close()

	// Check HTTP status code
	if resp.StatusCode != http.StatusOK {
		// Try to read the error response body for more details
		var errorBody []byte
		if resp.Body != nil {
			errorBody, _ = json.Marshal(resp.Body)
		}

		log.Error().
			Int("status_code", resp.StatusCode).
			Str("status", resp.Status).
			Str("url", urlPath).
			Str("track_id", trackId).
			Bytes("response_body", errorBody).
			Msg("Spotify API returned error status")

		// Provide more user-friendly error messages
		switch resp.StatusCode {
		case http.StatusNotFound:
			return nil, fmt.Errorf("track not found or not available in the specified market (track_id: %s)", trackId)
		case http.StatusUnauthorized:
			return nil, fmt.Errorf("unauthorized access to Spotify API - check access token")
		case http.StatusForbidden:
			return nil, fmt.Errorf("forbidden access to Spotify API - insufficient permissions")
		case http.StatusTooManyRequests:
			return nil, fmt.Errorf("rate limit exceeded for Spotify API")
		default:
			return nil, fmt.Errorf("spotify API error: %s (track_id: %s)", resp.Status, trackId)
		}
	}

	var recommendations SpotifyRecommendationsResponse
	err = json.NewDecoder(resp.Body).Decode(&recommendations)
	if err != nil {
		log.Error().Err(err).Msg("Error decoding recommendations response")
		return nil, err
	}
	return &recommendations, nil

}
