package responses

type SubmitApplicationResponse struct {
	RequestID   string               `json:"request_id"`
	CampusID    int                  `json:"campus_id"`
	AwardID     string               `json:"award_id"`
	Status      string               `json:"status"`
	CreatedAt   string               `json:"created_at"`
	Attachments []AttachmentResponse `json:"attachments"`
}

type AttachmentResponse struct {
	AttachmentID string `json:"attachment_id"`
	FileURL      string `json:"file_url"`
	Label        string `json:"label"`
}

type StudentProfileResponse struct {
	Prefix         string `json:"prefix"`
	Username       string `json:"username"`
	Fname          string `json:"fname"`
	Lname          string `json:"lname"`
	Year           int    `json:"year"`
	CampusID       int    `json:"campus_id"`
	FacultyName    string `json:"faculty_name"`
	DepartmentName string `json:"department_name"`
}

type AwardResponse struct {
	AwardID         string `json:"award_id"`
	AwardName       string `json:"award_name"`
	AwardType       string `json:"award_type"`
	Description     string `json:"description"`
	RequirementJSON string `json:"requirement_json"`
	IsActive        bool   `json:"is_active"`
	AcademicYear    int    `json:"academic_year"`
	Semester        int    `json:"semester"`
	TemplateFileURL string `json:"template_file_url"`
}

type ApplicationResponse struct {
	RequestID      string               `json:"request_id"`
	CampusID       int                  `json:"campus_id"`
	AwardID        string               `json:"award_id"`
	AwardName      string               `json:"award_name"`
	AcademicYear   int                  `json:"academic_year"`
	Semester       int                  `json:"semester"`
	Status         string               `json:"status"`
	CreatedAt      string               `json:"created_at"`
	OwnerPrefix    string               `json:"owner_prefix"`
	OwnerFName     string               `json:"owner_fname"`
	OwnerLName     string               `json:"owner_lname"`
	OwnerStudentID string               `json:"owner_student_id"`
	OwnerEmail     string               `json:"owner_email"`
	Attachments    []AttachmentResponse `json:"attachments"`
}

type IsAppliedResponse struct {
	IsApplied bool `json:"is_applied"`
}
