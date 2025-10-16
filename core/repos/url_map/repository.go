package urlmap

import (
	"assgn/core/domains/structs"
	"database/sql"
	"fmt"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) Insert(data structs.URLMap) error {
	_, err := r.DB.Exec(`INSERT INTO url_map (code, original_url, click_count, last_accessed_at, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		data.Code, data.OriginalURL, data.ClickCount, data.LastAccessedAt, data.CreatedAt)
	return err
}

func (r *Repository) GetByCode(code string) (*structs.URLMap, error) {
	rows, err := r.DB.Query(`SELECT code, original_url, created_at, click_count, last_accessed_at 
		FROM url_map WHERE code = $1`, code)
	if err != nil {
		return nil, err
	}
	var data structs.URLMap
	err = rows.Scan(&data.Code, &data.OriginalURL, &data.CreatedAt, &data.ClickCount, &data.LastAccessedAt)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (r *Repository) GetByOriginalURL(originalURL string) (*structs.URLMap, error) {
	fmt.Println("Getting by original URL:", originalURL)
	row, err := r.DB.Query(`SELECT code, original_url, created_at, click_count, last_accessed_at
		FROM url_map WHERE original_url = $1`, originalURL)
	if err != nil {
		return nil, err
	}
	var data structs.URLMap
	if is := row.Next(); !is {
		return nil, nil // No rows found
	}
	err = row.Scan(&data.Code, &data.OriginalURL, &data.CreatedAt, &data.ClickCount, &data.LastAccessedAt)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (r *Repository) Update(
	data structs.URLMapUpdateRequest,
) error {
	var updateValues structs.URLMap
	if data.ClickCount != nil {
		updateValues.ClickCount = *data.ClickCount
	}
	if data.LastAccessedAt != nil {
		updateValues.LastAccessedAt = *data.LastAccessedAt
	}

	_, err := r.DB.Exec(`
        UPDATE url_map
        SET 
            click_count = COALESCE($1, click_count),
            last_accessed_at = COALESCE($2, last_accessed_at)
        WHERE code = $3
    `, updateValues.ClickCount, updateValues.LastAccessedAt, data.Code)
	return err
}
