package requests

import (
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Username    string         `json:"username" validate:"required"`
	Email       string         `json:"email" validate:"required,email"`
	Prefix      string         `json:"prefix" validate:"required"`
	Fname       string         `json:"fname" validate:"required"`
	Lname       string         `json:"lname" validate:"required"`
	RefType     models.RefType `json:"ref_type" validate:"required"`
	RefID       string         `json:"ref_id" validate:"required,len=5"`
	RoleID      uuid.UUID      `json:"role_id" validate:"required"`
	DateOfBirth time.Time      `json:"date_of_birth" validate:"required"`
	ProfileURL  *string        `json:"profile_url"`
}

type AdminUpdateUserRequest struct {
	Username    string    `json:"username"`
	Prefix      string    `json:"prefix"`
	Fname       string    `json:"fname"`
	Lname       string    `json:"lname"`
	Email       string    `json:"email" validate:"omitempty,email"`
	DateOfBirth time.Time `json:"date_of_birth"`
	RefType     string    `json:"ref_type" validate:"omitempty,oneof=CAMPUS FACULTY DEPARTMENT"`
	RefID       string    `json:"ref_id"`
	RoleID      uuid.UUID `json:"role_id"`
	AuthProvider string    `json:"auth_provider"`
	ProfileURL   string    `json:"profile_url"`
}

type OauthGoogleRequest struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	Scopes       []string `json:"scopes"`
	Expiry       int64    `json:"expiry"`
}

type UpdateUserRequest struct {
	Username    *string         `json:"username"`
	Email       *string         `json:"email"`
	Prefix      *string         `json:"prefix"`
	Fname       *string         `json:"fname"`
	Lname       *string         `json:"lname"`
	RefType     *models.RefType `json:"ref_type"`
	RefID       *string         `json:"ref_id" validate:"omitempty,len=5"`
	RoleID      *uuid.UUID      `json:"role_id"`
	DateOfBirth *time.Time      `json:"date_of_birth"`
	ProfileURL  *string         `json:"profile_url"`
}