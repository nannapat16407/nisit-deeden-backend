package responses

type AdminAwardResponse struct {
    AwardID         string `json:"award_id"`
    CampusID        int    `json:"campus_id"`
    AwardType       string `json:"award_type"`
    AwardName       string `json:"award_name"`
    Description     string `json:"description"`
    IsActive        bool   `json:"is_active"`
    TemplateFileURL string `json:"template_file_url"`
    RequirementJSON string `json:"requirement_json"`
    PeriodID        string `json:"period_id"`
    AcademicYear    int    `json:"academic_year"`
    Semester        int    `json:"semester"`
}

type AwardDropdownResponse struct {
    AwardID   string `json:"id"`
    AwardName string `json:"name"`
}