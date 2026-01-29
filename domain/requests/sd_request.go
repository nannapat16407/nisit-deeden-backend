package requests

import (
    "time"
    "github.com/google/uuid"
)

type CreatePeriodRequest struct {
    AcademicYear int       `json:"academic_year"`
    Semester     int       `json:"semester"`
    PeriodStart  time.Time `json:"period_start"`
    PeriodEnd    time.Time `json:"period_end"`
    CampusID     int       `json:"campus_id"`
}

type CreateAwardRequest struct {
    CampusID        int       `json:"campus_id"`
    AwardType       string    `json:"award_type"`
    AwardName       string    `json:"award_name"`
    Description     string    `json:"description"`
    TemplateFileURL string    `json:"template_file_url"`
    RequirementJSON string    `json:"requirement_json"`
    PeriodID        uuid.UUID `json:"period_id"`
}

type UpdatePeriodRequest struct {
    AcademicYear int       `json:"academic_year"`
    Semester     int       `json:"semester"`
    PeriodStart  time.Time `json:"period_start"`
    PeriodEnd    time.Time `json:"period_end"`
}

type UpdateAwardRequest struct {
    AwardType       string `json:"award_type"`
    AwardName       string `json:"award_name"`
    IsActive        bool   `json:"is_active"`
    Description     string `json:"description"`
    TemplateFileURL string `json:"template_file_url"`
    RequirementJSON string `json:"requirement_json"`
}