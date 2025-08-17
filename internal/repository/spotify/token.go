package spotify

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type SpotifyTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func (o *Outbound) GetToken() (string, string, error) {
	if o.AccessToken == "" || o.ExpiresAt.Before(time.Now()) {
		err := o.generateToken()
		if err != nil {
			return "", "", err
		}
	}

	return o.AccessToken, o.TokenType, nil
}

func (o *Outbound) generateToken() error {
	formData := url.Values{}
	formData.Set("grant_type", "client_credentials")
	formData.Set("client_id", o.cfg.SpotifyConfig.ClientID)
	formData.Set("client_secret", o.cfg.SpotifyConfig.ClientSecret)

	encodedData := formData.Encode()

	reqUrl, err := http.NewRequest(http.MethodPost, "https://accounts.spotify.com/api/token", strings.NewReader(encodedData))
	if err != nil {
		log.Error().Err(err).Msg("Error creating token request")
		return err
	}
	reqUrl.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := o.client.Do(reqUrl)
	if err != nil {
		log.Error().Err(err).Msg("Error getting token")
		return err
	}
	defer resp.Body.Close()

	var token SpotifyTokenResponse
	err = json.NewDecoder(resp.Body).Decode(&token)
	if err != nil {
		log.Error().Err(err).Msg("Error decoding token response")
		return err
	}
	o.AccessToken = token.AccessToken
	o.TokenType = token.TokenType
	o.ExpiresAt = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)

	return nil
}
