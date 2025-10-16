package handlers

import (
	"assgn/core/domains/ports"

	"github.com/gin-gonic/gin"
)

func GroupRoutes(router *gin.Engine, handler ports.URLMapHandler) {
	group := router.Group("/api")
	{
		group.POST("/shorten", handler.CreateShortURL)
	}
}
