package users

import (
	"music-catalogue/internal/configs"
	"music-catalogue/internal/models/users"
)

//go:generate mockgen -source=service.go -destination=service-mock.go -package=users
type repository interface {
	CreateUser(model users.User) error
	GetUser(email, username string, id uint) (*users.User, error)
}

type Service struct {
	cfg      *configs.Config
	userRepo repository
}

func NewService(cfg *configs.Config, userRepo repository) *Service {
	return &Service{cfg, userRepo}
}
