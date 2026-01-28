package requests

import "github.com/google/uuid"

type CreateApplicationRequest struct {
	CampusID int       `json:"campus_id"`
	AwardID  uuid.UUID `json:"award_id"`
}