package requests

import "time"

// GoogleOAuthCallbackRequest represents the OAuth callback request
type GoogleOAuthCallbackRequest struct {
	Code  string `json:"code" validate:"required"`
	State string `json:"state" validate:"required"`
}
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"` 
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
}

type GoogleAuthURLResponse struct {
	URL string `json:"url"`
}

type RegisterStudentRequest struct {
    Prefix         string    `json:"prefix"`
    Username       string    `json:"username"`
    Fname          string    `json:"fname"`
    Lname          string    `json:"lname"`
    CampusID       int       `json:"campus"`
    FacultyName    string    `json:"faculty_name"`
    DepartmentName string    `json:"department_name"`
    Email          string    `json:"email"`
    ProfileURL     string    `json:"profile_url"`
    DateOfBirth    time.Time `json:"date_of_birth"`
}