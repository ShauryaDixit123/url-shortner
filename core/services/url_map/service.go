package urlmap

import (
	"assgn/core/domains/ports"
	"assgn/core/domains/structs"
	"assgn/utils"
	"fmt"
	"time"
)

var secretKey = "it's a secret bro..."

type Service struct {
	URLMapRepository ports.URLMapRepository
}

func NewService(urlMapRepo ports.URLMapRepository) *Service {
	return &Service{URLMapRepository: urlMapRepo}
}

func (s *Service) FindOrCreateCode(data structs.URLMapCreateRequest) (structs.URLMap, error) {
	if urlMap, err := s.URLMapRepository.GetByOriginalURL(data.OriginalURL); err != nil {
		return structs.URLMap{}, err
	} else {
		if urlMap != nil {
			cc := urlMap.ClickCount + 1
			lastAcc := time.Now().UTC().Format(time.RFC3339)
			if err := s.URLMapRepository.Update(structs.URLMapUpdateRequest{
				Code:           urlMap.Code,
				ClickCount:     &cc,
				LastAccessedAt: &lastAcc,
			}); err != nil {
				return structs.URLMap{}, err
			}
			return *urlMap, nil
		}
	}
	code := utils.GenerateShortCodeWithRetry(data.OriginalURL, secretKey, 8)
	fmt.Println(time.Now().UTC().Format(time.RFC3339), "zxczxczx")
	urlMap := structs.URLMap{
		Code:           code,
		OriginalURL:    data.OriginalURL,
		ClickCount:     1,
		LastAccessedAt: time.Now().UTC().Format(time.RFC3339),
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.URLMapRepository.Insert(urlMap); err != nil {
		return structs.URLMap{}, err
	}
	return urlMap, nil
}

// setup of handlers and wire for Dependency injection pending....TBD
