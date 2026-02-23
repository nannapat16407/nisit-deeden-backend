package requests

type CreateFacultyRequest struct {
	CampusID    int    `json:"campus_id" validate:"required"`
	FacultyName string `json:"faculty_name" validate:"required"`
}

type UpdateFacultyRequest struct {
	FacultyName *string `json:"faculty_name,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}