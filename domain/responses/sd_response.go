package responses

type SDAwardResponse struct {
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

type AwardSummaryResponse struct {
	AwardID         string `json:"award_id"`
	AwardName       string `json:"award_name"`
	AwardType       string `json:"award_type"`
	Description     string `json:"description"`
	RequirementJSON string `json:"requirement_json"`
	TemplateFileURL string `json:"template_file_url"`
	IsActive        bool   `json:"is_active"`
	PeriodID        string `json:"period_id"`
}

type PeriodWithAwardsResponse struct {
	PeriodID     string                 `json:"period_id"`
	AcademicYear int                    `json:"academic_year"`
	Semester     int                    `json:"semester"`
	Awards       []AwardSummaryResponse `json:"awards"`
}

type PeriodResponse struct {
	PeriodID     string `json:"period_id"`
	AcademicYear int    `json:"academic_year"`
	Semester     int    `json:"semester"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	IsActive     bool   `json:"is_active"`
}

type PeriodDetailResponse struct {
	PeriodID         string         `json:"period_id"`
	AcademicYear     int            `json:"academic_year"`
	Semester         int            `json:"semester"`
	PeriodStart      string         `json:"period_start"`
	PeriodEnd        string         `json:"period_end"`
	CampusID         int            `json:"campus_id"`
	Campus           CampusResponse `json:"campus"`
	CommitteeFileURL string         `json:"committee_file_url"`
	PresidentFileURL string         `json:"president_file_url"`
}

type AwardDetailResponse struct {
	CampusID        int            `json:"campus_id"`
	AwardID         string         `json:"award_id"`
	AwardType       string         `json:"award_type"`
	AwardName       string         `json:"award_name"`
	IsActive        bool           `json:"is_active"`
	Description     string         `json:"description"`
	TemplateFileURL string         `json:"template_file_url"`
	RequirementJSON string         `json:"requirement_json"`
	PeriodID        string         `json:"period_id"`
	Campus          CampusResponse `json:"campus"`
}
