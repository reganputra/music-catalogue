package users

import (
	"music-catalogue/internal/models/users"

	"github.com/gin-gonic/gin"
)

//go:generate mockgen -source=handler.go -destination=handler-mock-test.go -package=users
type service interface {
	SignUp(request users.SignUpRequest) error
	Login(req users.LoginRequest) (string, error)
}

type Handler struct {
	engine      *gin.Engine
	userService service
}

func NewHandler(engine *gin.Engine, userService service) *Handler {
	return &Handler{
		engine,
		userService,
	}
}

func (h *Handler) RegisterRoutes() {
	route := h.engine.Group("/users")
	route.POST("/register", h.SignUp)
	route.POST("/login", h.Login)
}
