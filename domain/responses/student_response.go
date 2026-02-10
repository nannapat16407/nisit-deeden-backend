package responses

type SubmitApplicationResponse struct {
    RequestID    string               `json:"request_id"`
    CampusID     int                  `json:"campus_id"`
    AwardID      string               `json:"award_id"`
    Status       string               `json:"status"`
    CreatedAt    string               `json:"created_at"`
    Attachments  []AttachmentResponse `json:"attachments"`
}

type AttachmentResponse struct {
    AttachmentID string `json:"attachment_id"`
    FileURL      string `json:"file_url"`
}