package utils

import (
    "time"
    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
)

func MapToSubmitResponse(m *models.Request) responses.SubmitApplicationResponse {
    attachments := make([]responses.AttachmentResponse, 0)
    for _, a := range m.Attachments {
        attachments = append(attachments, responses.AttachmentResponse{
            AttachmentID: a.AttachmentID.String(),
            FileURL:      a.FileURL,
        })
    }

    return responses.SubmitApplicationResponse{
        RequestID:   m.RequestID.String(),
        CampusID:    m.CampusID,
        AwardID:     m.AwardID.String(),
        Status:      string(m.Status),
        CreatedAt:   m.CreatedAt.Format(time.RFC3339),
        Attachments: attachments,
    }
}

func MapToSubmitResponses(requests []*models.Request) []responses.SubmitApplicationResponse {
    mapped := make([]responses.SubmitApplicationResponse, 0) 
    
    for _, r := range requests {
        mapped = append(mapped, MapToSubmitResponse(r))
    }
    return mapped
}

func MapToAwardResponse(m *models.Award) responses.AwardResponse {
    if m == nil {
        return responses.AwardResponse{}
    }

    return responses.AwardResponse{
        AwardID:      m.AwardID.String(),
        AwardName:    m.AwardName,
        AwardType:    m.AwardType,
        Description:  m.Description,
        IsActive:     m.IsActive,
        AcademicYear: m.Period.AcademicYear,
        Semester:     m.Period.Semester,
        TemplateFileURL: m.TemplateFileURL,
    }
}

func MapToAwardResponses(awards []*models.Award) []responses.AwardResponse {
    mapped := make([]responses.AwardResponse, 0)
    for _, a := range awards {
        mapped = append(mapped, MapToAwardResponse(a))
    }
    return mapped
}

func MapToAdminAwardResponse(m *models.Award) responses.AdminAwardResponse {
    if m == nil {
        return responses.AdminAwardResponse{}
    }

    return responses.AdminAwardResponse{
        AwardID:         m.AwardID.String(),
        CampusID:        m.CampusID,
        AwardType:       m.AwardType,
        AwardName:       m.AwardName,
        Description:     m.Description,
        IsActive:        m.IsActive,
        TemplateFileURL: m.TemplateFileURL,
        RequirementJSON: m.RequirementJSON,
        PeriodID:        m.PeriodID.String(),
        AcademicYear:    m.Period.AcademicYear,
        Semester:        m.Period.Semester,
    }
}