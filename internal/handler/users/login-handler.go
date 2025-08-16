package users

import (
	"music-catalogue/internal/models/users"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) Login(c *gin.Context) {
	var req users.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	accessToken, err := h.userService.Login(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := users.LoginResponse{
		AccessToken: accessToken,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   resp,
	})
}
