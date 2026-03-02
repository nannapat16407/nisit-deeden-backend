package responses

type PeriodAwardsResponse struct {
    PeriodID string            `json:"period_id"`
    Awards   []AwardResponse   `json:"awards"`
}

type AwardTemplateResponse struct {
	AwardID         string `json:"award_id"`
	AwardName       string `json:"award_name"`
	TemplateFileURL string `json:"template_file_url"`
}