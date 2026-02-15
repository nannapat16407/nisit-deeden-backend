package responses

type AnnouncementResponse struct {
    AnnouncementID string `json:"announcement_id"`
    Title          string `json:"title"`
    Description    string `json:"description"`
    IsActive       bool   `json:"is_active"`
    CreatedAt      string `json:"created_at"`
}