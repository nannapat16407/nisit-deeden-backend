package requests

import "github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"

type CreateRoleRequest struct {
    RoleName string         `json:"role_name" validate:"required"`
    RefType  models.RefType `json:"ref_type" validate:"required"`
    RefID    string         `json:"ref_id" validate:"required,len=5"`
}

type UpdateRoleRequest struct {
    RoleName *string `json:"role_name,omitempty"`
}