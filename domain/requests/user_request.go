package requests

import "github.com/google/uuid"

type CreateUserRequest struct {
    Fname                  string    `json:"fname" validate:"required"`
    Lname                  string    `json:"lname" validate:"required"`
    Email                  string    `json:"email" validate:"required,email"`
    AssociatedDepartmentID uuid.UUID `json:"associated_department_id" validate:"required"`
    RoleID                 uuid.UUID `json:"role_id" validate:"required"`
    AuthProvider           string    `json:"auth_provider"`
}

type AdminUpdateUserRequest struct {
	Fname                  string    `json:"first_name"`
	Lname                  string    `json:"last_name"`
	Email                  string    `json:"email"`
	AssociatedDepartmentID uuid.UUID `json:"associated_department_id"`
	RoleID                 uuid.UUID `json:"role_id"`
	AuthProvider           string    `json:"auth_provider"`
	ProfileURL             string    `json:"profile_url"`
}

type OauthGoogleRequest struct {
	AccessToken string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Scopes       []string `json:"scopes"`
	Expiry       int64    `json:"expiry"`
}