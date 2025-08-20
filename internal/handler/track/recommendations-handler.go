package track

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetRecommendations(c *gin.Context) {
	ctx := c.Request.Context()

	trackId := c.Query("trackId")
	limitStr := c.Query("limit")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	userId := c.GetUint("userId")

	resp, err := h.service.GetRecommendations(ctx, userId, limit, trackId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
