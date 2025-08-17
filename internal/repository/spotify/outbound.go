package spotify

import (
	"music-catalogue/internal/configs"
	"music-catalogue/pkg/http"
	"time"
)

type Outbound struct {
	cfg         *configs.Config
	client      http.HttpClient
	AccessToken string
	TokenType   string
	ExpiresAt   time.Time
}

func NewOutbound(cfg *configs.Config, client http.HttpClient) *Outbound {
	return &Outbound{
		cfg:    cfg,
		client: client,
	}
}
