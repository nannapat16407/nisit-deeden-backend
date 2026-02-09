package requests

type ReviewAction string

const (
    ActionApprove ReviewAction = "approve"
    ActionReject  ReviewAction = "reject"
)

type ReviewRequest struct {
    Action  ReviewAction `json:"action" validate:"required,oneof=approve reject"`
    Comment string       `json:"comment"`
}