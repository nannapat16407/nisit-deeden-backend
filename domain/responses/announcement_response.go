package responses

type AnnouncementResponse struct {
    AnnouncementID string `json:"announcement_id"`
    Title          string `json:"title"`
    Description    string `json:"description"`
    IsActive       bool   `json:"is_active"`
    CampusName     string `json:"campus_name"`
    CreatedAt      string `json:"created_at"`
}