package responses

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type RoleResponse struct {
    RoleID   uuid.UUID      `json:"role_id"`
    RoleName string         `json:"role_name"`
    RefType  models.RefType `json:"ref_type"`
    RefID    string         `json:"ref_id"`
}