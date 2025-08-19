package tracks_activities

import "gorm.io/gorm"

type TracksActivity struct {
	gorm.Model
	UserId    uint   `gorm:"not null"`
	SpotifyId string `gorm:"not null"`
	IsLiked   *bool
	CreatedBy string `gorm:"not null"`
	UpdatedBy string `gorm:"not null"`
}

type TracksActivityRequest struct {
	SpotifyId string `json:"spotifyId"`
	IsLiked   *bool  `json:"isLiked"`
}
