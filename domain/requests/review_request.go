package requests

import "mime/multipart"

type ReviewAction string

const (
    ActionApprove ReviewAction = "approve"
    ActionReject  ReviewAction = "reject"
)

type ReviewRequest struct {
    Action  ReviewAction `json:"action" validate:"required,oneof=approve reject"`
    Comment string       `json:"comment"`
}

type DeanReviewRequest struct {
    Action  ReviewAction          `form:"action" validate:"required,oneof=approve reject"`
    Comment string                `form:"comment"`
    File    *multipart.FileHeader `form:"signed_file"`
}