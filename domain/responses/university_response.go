package responses

type CampusResponse struct {
    CampusID   int    `json:"id"`
    CampusName string `json:"name"`
}

type FacultyResponse struct {
    FacultyID   int    `json:"id"`
    FacultyName string `json:"name"`
}

type DepartmentResponse struct {
    DepartmentID   int    `json:"id"`
    DepartmentName string `json:"name"`
}