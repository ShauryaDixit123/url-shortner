package structs

type URLMap struct {
	Code           string `json:"code"`
	OriginalURL    string `json:"original_url"`
	CreatedAt      string `json:"created_at"`
	ClickCount     int    `json:"click_count,omitempty"`
	LastAccessedAt string `json:"last_accessed_at,omitempty"`
}
type URLMapCreateRequest struct {
	OriginalURL string `json:"original_url" binding:"required"`
}
type URLMapUpdateRequest struct {
	Code           string  `json:"code" binding:"required"`
	ClickCount     *int    `json:"click_count,omitempty"`
	LastAccessedAt *string `json:"last_accessed_at,omitempty"`
}
