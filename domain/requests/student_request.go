package requests

import (
	"mime/multipart"

	"github.com/google/uuid"
)

type CreateApplicationRequest struct {
    CampusID int                   `form:"campus_id"` 
    AwardID  uuid.UUID             `form:"award_id"`
    File     *multipart.FileHeader `form:"file"`
}