package users

import (
	"errors"
	"music-catalogue/internal/models/users"
	"music-catalogue/pkg/jwt"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (s *Service) Login(req users.LoginRequest) (string, error) {
	userDetail, err := s.userRepo.GetUser(req.Email, "", 0)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Error().Err(err).Msg("Error getting user")
		return "", err
	}
	if userDetail == nil {
		return "", errors.New("user not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(userDetail.Password), []byte(req.Password))
	if err != nil {
		return "", errors.New("invalid password")
	}

	accessToken, err := jwt.CreateToken(int64(userDetail.ID), userDetail.Username, s.cfg.Service.SecretJWT)
	if err != nil {
		log.Error().Err(err).Msg("Error creating token")
		return "", err
	}
	return accessToken, nil

}
