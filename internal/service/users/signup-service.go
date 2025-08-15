package users

import (
	"music-catalogue/internal/models/users"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (s *Service) SignUp(request users.SignUpRequest) error {

	// Check if a user exists
	existingUser, err := s.repo.GetUser(request.Email, request.Username, 0)
	if err != nil {
		log.Error().Err(err).Msg("Error getting user")
		return err
	}
	if existingUser != nil {
		log.Error().Msg("User already exists")
	}

	pass, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("Error hashing password")
		return err
	}
	model := users.User{
		Email:     request.Email,
		Username:  request.Username,
		Password:  string(pass),
		CreatedBy: request.Email,
		UpdatedBy: request.Email,
	}
	return s.repo.CreateUser(model)
}
