package requests

import (
	"mime/multipart"

	"github.com/google/uuid"
)

type CreateApplicationRequest struct {
    CampusID int                   `form:"campus_id"` 
    AwardID  uuid.UUID             `form:"award_id"`
    Files    []*multipart.FileHeader `form:"files"`
}