package tracks

import (
	tracks_activities "music-catalogue/internal/models/tracks-activities"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) UpsertTrackActivity(c *gin.Context) {
	ctx := c.Request.Context()

	var request tracks_activities.TracksActivityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId := c.GetUint("userId")
	err := h.service.UpsertTrackActivity(ctx, userId, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Track activity updated successfully"})
}
