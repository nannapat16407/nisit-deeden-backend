package requests

type BulkReviewRequest struct {
    ApproveIDs []string `json:"approve_ids"`
    RejectIDs  []string `json:"reject_ids"`
    Comment    string   `json:"comment"`
}