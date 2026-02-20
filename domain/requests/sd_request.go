package requests

import (
	"mime/multipart"
	"time"

	"github.com/google/uuid"
)

type CreatePeriodRequest struct {
    AcademicYear int       `json:"academic_year"`
    Semester     int       `json:"semester"`
    PeriodStart  time.Time `json:"period_start"`
    PeriodEnd    time.Time `json:"period_end"`
    IsActive     bool      `json:"is_active"`
}

type CreateAwardRequest struct {
    AwardType       string                `form:"award_type"`
    AwardName       string                `form:"award_name"`
    Description     string                `form:"description"`
    RequirementJSON string                `form:"requirement_json"`
    PeriodID        uuid.UUID             `form:"period_id"`
    TemplateFile    *multipart.FileHeader `form:"template_file"`
}

type UpdatePeriodRequest struct {
    AcademicYear int       `json:"academic_year"`
    Semester     int       `json:"semester"`
    PeriodStart  time.Time `json:"period_start"`
    PeriodEnd    time.Time `json:"period_end"`
    IsActive     bool      `json:"is_active"`
}

type UpdateAwardRequest struct {
    AwardType       string `json:"award_type"`
    AwardName       string `json:"award_name"`
    IsActive        bool   `json:"is_active"`
    Description     string `json:"description"`
    TemplateFile    *multipart.FileHeader `json:"template_file"`
    RequirementJSON string `json:"requirement_json"`
}

type CreateAnnouncementRequest struct {
    Title   string `json:"title"`
    Description string `json:"description"`
    CampusID int    `json:"campus_id"`
}

type UpdateAnnouncementRequest struct {
    Title   string `json:"title"`
    Description string `json:"description"`
    IsActive bool   `json:"is_active"`
}

type UpdateAwardTypeRequest struct {
    NewAwardID string `json:"new_award_id"`
}