package requests

import "github.com/nannapat16407/nisit-deeden-backend/domain/models"

type CreateRoleRequest struct {
    RoleName string         `json:"role_name" validate:"required"`
    RefType  models.RefType `json:"ref_type" validate:"required"`
    RefID    string         `json:"ref_id" validate:"required,len=5"`
}

type UpdateRoleRequest struct {
    RoleName *string `json:"role_name,omitempty"`
}