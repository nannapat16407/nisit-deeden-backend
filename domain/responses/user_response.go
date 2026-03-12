package responses

import (
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type UserInfoResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`

}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Expiry       int64  `json:"expiry"`
}

type UserResponse struct {
    UserID      uuid.UUID       `json:"user_id"`
    Username    string          `json:"username"`
    Email       string          `json:"email"`
    Prefix      string          `json:"prefix"`
    Fname       string          `json:"fname"`
    Lname       string          `json:"lname"`
    RefType     models.RefType  `json:"ref_type"`
    RefID       string          `json:"ref_id"`
    RoleName    string          `json:"role_name"`
    DateOfBirth time.Time       `json:"date_of_birth"`
    ProfileURL  *string         `json:"profile_url"`
}

type UserProfileResponse struct {
	UserID         uuid.UUID       `json:"user_id"`
	Prefix         string  `json:"prefix"`
	Username       string  `json:"username"`
	Fname          string  `json:"fname"`
	Lname          string  `json:"lname"`
	Email          string  `json:"email"`
	CampusName     string  `json:"campus_name"`
	FacultyName    *string `json:"faculty_name"`
	DepartmentName *string `json:"department_name"`
}