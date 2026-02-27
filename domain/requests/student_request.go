package requests

import (
	"mime/multipart"

	"github.com/google/uuid"
)

type CreateApplicationRequest struct {
    AwardID  uuid.UUID
    CampusID int
    Files    map[string]*multipart.FileHeader 
}

type AwardRequirement struct {
    Label      string   `json:"label"`
    Type       string   `json:"type"`
    Required   bool     `json:"required"`
    Extensions []string `json:"extensions"`
}