package responses

type PeriodAwardsResponse struct {
    PeriodID string            `json:"period_id"`
    Awards   []AwardResponse   `json:"awards"`
}