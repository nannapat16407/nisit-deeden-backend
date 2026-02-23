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