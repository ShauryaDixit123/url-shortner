package handlers

import (
	"assgn/core/domains/ports"
	"assgn/core/domains/structs"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	URLMapService ports.URLMapService
}

func New(
	urlMapService ports.URLMapService,
) *Handler {
	return &Handler{
		URLMapService: urlMapService,
	}
}

func (h *Handler) CreateShortURL(
	ctx *gin.Context,
) {
	var req structs.URLMapCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	urlNew, er := h.URLMapService.FindOrCreateCode(req)
	if er != nil {
		ctx.JSON(500, gin.H{"error": er.Error()})
		return
	}
	ctx.JSON(200, urlNew)
}
