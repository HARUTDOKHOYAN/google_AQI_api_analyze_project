package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health responds with the service status. Used for liveness/readiness probes.
//
// @Summary      Health check
// @Description  Returns the service status, used for liveness/readiness probes.
// @Tags         system
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /health [get]
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Ping is a simple example endpoint under the v1 API group.
//
// @Summary      Ping
// @Description  Example protected endpoint that responds with "pong". Requires a Bearer JWT.
// @Tags         example
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /api/v1/ping [get]
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}
