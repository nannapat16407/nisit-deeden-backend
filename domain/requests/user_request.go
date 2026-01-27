package requests

import (
	"time"
	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Username    string    `json:"username" validate:"required"`
	Password    string    `json:"password" validate:"required,min=8"`
	Prefix      string    `json:"prefix" validate:"required"`
	Fname       string    `json:"fname" validate:"required"`
	Lname       string    `json:"lname" validate:"required"`
	Email       string    `json:"email" validate:"required,email"`
	DateOfBirth time.Time `json:"date_of_birth" validate:"required"`
	RefType     string    `json:"ref_type" validate:"required,oneof=CAMPUS FACULTY DEPARTMENT"`
	RefID       string    `json:"ref_id" validate:"required"`
	RoleID      uuid.UUID `json:"role_id" validate:"required"`
	ProfileURL  string    `json:"profile_url"`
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