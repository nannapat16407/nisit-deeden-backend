package responses

type DepartmentDetailResponse struct {
    CampusID       int    `json:"campus_id"`
    FacultyID      int    `json:"faculty_id"`
    DepartmentID   int    `json:"department_id"`
    RefID          string `json:"ref_id"`
    DepartmentName string `json:"department_name"`
    IsActive       bool   `json:"is_active"`
}