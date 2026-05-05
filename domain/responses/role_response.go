package responses

import (
	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/google/uuid"
)

type RoleResponse struct {
    RoleID   uuid.UUID      `json:"role_id"`
    RoleName string         `json:"role_name"`
    RefType  models.RefType `json:"ref_type"`
    RefID    string         `json:"ref_id"`
}