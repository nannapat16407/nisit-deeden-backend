package responses

type CampusResponse struct {
    CampusID   int    `json:"id"`
    CampusName string `json:"name"`
    IsActive   bool   `json:"is_active"`
}

type FacultyResponse struct {
    FacultyID   int    `json:"id"`
    CampusID    int    `json:"campus_id"`
    FacultyName string `json:"name"`
    IsActive    bool   `json:"is_active"`
}

type DepartmentResponse struct {
    DepartmentID   int    `json:"id"`
    DepartmentName string `json:"name"`
    IsActive       bool   `json:"is_active"`
}

type PeriodHistoryResponse struct {
	PeriodID     string                `json:"period_id"`
	AcademicYear int                   `json:"academic_year"`
	Semester     int                   `json:"semester"`
	Awards       []AwardHistoryResponse `json:"awards"`
}

type AwardHistoryResponse struct {
	AwardID   string                `json:"award_id"`
	AwardName string                `json:"award_name"`
	Users     []SuccessUserResponse `json:"users"`
}

type SuccessUserResponse struct {
	Fname          string  `json:"fname"`
	Lname          string  `json:"lname"`
	CampusName     string  `json:"campus_name"`
	FacultyName    *string `json:"faculty_name"`
	DepartmentName *string `json:"department_name"`
}