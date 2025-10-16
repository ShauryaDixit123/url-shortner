package ports

import (
	"assgn/core/domains/structs"

	"github.com/gin-gonic/gin"
)

type URLMapRepository interface {
	Insert(data structs.URLMap) error
	GetByCode(code string) (*structs.URLMap, error)
	GetByOriginalURL(originalURL string) (*structs.URLMap, error)
	Update(
		data structs.URLMapUpdateRequest,
	) error
}

type URLMapService interface {
	FindOrCreateCode(data structs.URLMapCreateRequest) (structs.URLMap, error)
}

type URLMapHandler interface {
	CreateShortURL(ctx *gin.Context)
}
