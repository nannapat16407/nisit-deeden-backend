package utils

import (
	"fmt"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
)

func MapToSubmitResponse(m *models.Request) responses.SubmitApplicationResponse {
	attachments := make([]responses.AttachmentResponse, 0)
	for _, a := range m.Attachments {
		attachments = append(attachments, responses.AttachmentResponse{
			AttachmentID: a.AttachmentID.String(),
			FileURL:      a.FileURL,
			Label:        a.Label,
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

func MapToApplicationResponses(requests []*models.Request) []responses.ApplicationResponse {
	mapped := make([]responses.ApplicationResponse, 0)

	for _, r := range requests {
		attachmentRes := make([]responses.AttachmentResponse, 0)
		for _, att := range r.Attachments {
			attachmentRes = append(attachmentRes, responses.AttachmentResponse{
				AttachmentID: att.AttachmentID.String(),
				FileURL:      att.FileURL,
			})
		}

		mapped = append(mapped, responses.ApplicationResponse{
			RequestID:      r.RequestID.String(),
			CampusID:       r.CampusID,
			AwardID:        r.AwardID.String(),
			AwardName:      r.Award.AwardName,
			AcademicYear:   r.Award.Period.AcademicYear,
			Semester:       r.Award.Period.Semester,
			Status:         string(r.Status),
			CreatedAt:      r.CreatedAt.Format("02 Jan 2006 15:04"),
			OwnerPrefix:    r.Owner.Prefix,
			OwnerFName:     r.Owner.Fname,
			OwnerLName:     r.Owner.Lname,
			OwnerStudentID: r.Owner.Username,
			OwnerEmail:     r.Owner.Email,
			Attachments:    attachmentRes,
		})
	}
	return mapped
}

func MapToAwardResponse(m *models.Award) responses.AwardResponse {
	if m == nil {
		return responses.AwardResponse{}
	}

	return responses.AwardResponse{
		AwardID:         m.AwardID.String(),
		AwardName:       m.AwardName,
		AwardType:       m.AwardType,
		Description:     m.Description,
		IsActive:        m.IsActive,
		AcademicYear:    m.Period.AcademicYear,
		Semester:        m.Period.Semester,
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

func MapToSDAwardResponse(m *models.Award) responses.SDAwardResponse {
	if m == nil {
		return responses.SDAwardResponse{}
	}

	return responses.SDAwardResponse{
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

func MapToRequestDetailResponse(m *models.Request) responses.RequestDetailResponse {
	statusThaiMap := map[string]string{
		"PENDING_HEAD":          "รอหัวหน้าภาควิชาพิจารณา",
		"PENDING_VICEDEAN":      "รอรองคณบดีพิจารณา",
		"PENDING_DEAN":          "รอคณบดีพิจารณา",
		"PENDING_SD":            "รอกองพัฒนานิสิตพิจารณา",
		"PENDING_COMMITTEE":     "รอคณะกรรมการพิจารณา",
		"PENDING_PRESIDENT":     "รออธิการบดีพิจารณา",
		"NEEDS_DOCS":            "ขอเอกสารเพิ่มเติม (โปรดแก้ไข)",
		"REJECTED_BY_HEAD":      "ถูกปฏิเสธโดยหัวหน้าภาควิชา",
		"REJECTED_BY_VICEDEAN":  "ถูกปฏิเสธโดยรองคณบดี",
		"REJECTED_BY_DEAN":      "ถูกปฏิเสธโดยคณบดี",
		"REJECTED_BY_COMMITTEE": "ถูกปฏิเสธโดยคณะกรรมการ",
		"REJECTED_BY_PRESIDENT": "ถูกปฏิเสธโดยอธิการบดี",
		"COMPLETED":              "อนุมัติแล้ว",
	}

    timeline := []responses.TimelineLog{}
    for _, l := range m.Logs {
        approverFullName := fmt.Sprintf("%s %s %s", l.Approver.Prefix, l.Approver.Fname, l.Approver.Lname)
        
        if l.Approver.Fname == "" {
            approverFullName = "หัวหน้าภาควิชา/เจ้าหน้าที่" 
        }

        timeline = append(timeline, responses.TimelineLog{
            Action:       string(l.Status), 
            Comment:      l.Comment,
            ApproverName: approverFullName,
            Timestamp:    l.Time, 
        })
    }

    studentFullName := fmt.Sprintf("%s %s %s", m.Owner.Prefix, m.Owner.Fname, m.Owner.Lname)

    return responses.RequestDetailResponse{
        RequestID:    m.RequestID.String(),
        AwardName:    m.Award.AwardName,
        AcademicYear: m.Award.Period.AcademicYear,
        Semester:     m.Award.Period.Semester,
        CampusName:   m.Campus.CampusName,
        Status:       string(m.Status),
        StatusThai:   statusThaiMap[string(m.Status)],
        CreatedAt:    m.CreatedAt,
        StudentName:  studentFullName,
        Logs:         timeline,
    }
}

func MapToDepartmentRequestResponses(requests []*models.Request) []responses.DepartmentRequestResponse {
	statusThaiMap := map[string]string{
		"PENDING_HEAD":          "รอหัวหน้าภาควิชาพิจารณา",
		"PENDING_VICEDEAN":      "รอรองคณบดีพิจารณา",
		"PENDING_DEAN":          "รอคณบดีพิจารณา",
		"PENDING_SD":            "รอกองพัฒนานิสิตพิจารณา",
		"PENDING_COMMITTEE":     "รอคณะกรรมการพิจารณา",
		"PENDING_PRESIDENT":     "รออธิการบดีพิจารณา",
		"NEEDS_DOCS":            "ขอเอกสารเพิ่มเติม (โปรดแก้ไข)",
		"REJECTED_BY_HEAD":      "ถูกปฏิเสธโดยหัวหน้าภาควิชา",
		"REJECTED_BY_VICEDEAN":  "ถูกปฏิเสธโดยรองคณบดี",
		"REJECTED_BY_DEAN":      "ถูกปฏิเสธโดยคณบดี",
		"REJECTED_BY_COMMITTEE": "ถูกปฏิเสธโดยคณะกรรมการ",
		"REJECTED_BY_PRESIDENT": "ถูกปฏิเสธโดยอธิการบดี",
		"COMPLETED":              "อนุมัติแล้ว",
	}

	mapped := make([]responses.DepartmentRequestResponse, 0)
	for _, r := range requests {
		mapped = append(mapped, responses.DepartmentRequestResponse{
			RequestID:    r.RequestID.String(),
			StudentID:    r.Owner.Username,
			StudentName:  r.Owner.Fname + " " + r.Owner.Lname,
			AwardName:    r.Award.AwardName,
			AcademicYear: r.Award.Period.AcademicYear,
			Semester:     r.Award.Period.Semester,
			Status:       string(r.Status),
			StatusThai:   statusThaiMap[string(r.Status)],
			CreatedAt:    r.CreatedAt,
		})
	}
	return mapped
}

func MapToFacultyRequestResponses(requests []*models.Request) []responses.FacultyRequestResponse {
	statusThaiMap := map[string]string{
		"PENDING_HEAD":          "รอหัวหน้าภาควิชาพิจารณา",
		"PENDING_VICEDEAN":      "รอรองคณบดีพิจารณา",
		"PENDING_DEAN":          "รอคณบดีพิจารณา",
		"PENDING_SD":            "รอกองพัฒนานิสิตพิจารณา",
		"PENDING_COMMITTEE":     "รอคณะกรรมการพิจารณา",
		"PENDING_PRESIDENT":     "รออธิการบดีพิจารณา",
		"NEEDS_DOCS":            "ขอเอกสารเพิ่มเติม (โปรดแก้ไข)",
		"REJECTED_BY_HEAD":      "ถูกปฏิเสธโดยหัวหน้าภาควิชา",
		"REJECTED_BY_VICEDEAN":  "ถูกปฏิเสธโดยรองคณบดี",
		"REJECTED_BY_DEAN":      "ถูกปฏิเสธโดยคณบดี",
		"REJECTED_BY_COMMITTEE": "ถูกปฏิเสธโดยคณะกรรมการ",
		"REJECTED_BY_PRESIDENT": "ถูกปฏิเสธโดยอธิการบดี",
		"COMPLETED":              "อนุมัติแล้ว",
	}

	mapped := make([]responses.FacultyRequestResponse, 0)
	for _, r := range requests {
		mapped = append(mapped, responses.FacultyRequestResponse{
			RequestID:    r.RequestID.String(),
			StudentID:    r.Owner.Username,
			StudentName:  r.Owner.Fname + " " + r.Owner.Lname,
			AwardName:    r.Award.AwardName,
			AcademicYear: r.Award.Period.AcademicYear,
			Semester:     r.Award.Period.Semester,
			Status:       string(r.Status),
			StatusThai:   statusThaiMap[string(r.Status)],
			CreatedAt:    r.CreatedAt,
		})
	}
	return mapped
}

func MapToAnnouncementResponses(announcements []*models.Announcement) []responses.AnnouncementResponse {
	mapped := make([]responses.AnnouncementResponse, 0)
	for _, a := range announcements {
		mapped = append(mapped, responses.AnnouncementResponse{
			AnnouncementID: a.AnnouncementID.String(),
			Title:          a.Title,
			Description:    a.Description,
			IsActive:       a.IsActive,
			CampusName:     a.Campus.CampusName,
			CreatedAt:      a.CreatedAt.Format("02 Jan 2006 15:04"),
		})
	}
	return mapped
}

func MapToPeriodDetailResponse(p *models.Period) responses.PeriodDetailResponse {
	awardResponses := make([]responses.AwardDetailResponse, 0)
	for _, a := range p.Awards {
		awardResponses = append(awardResponses, responses.AwardDetailResponse{
			CampusID:        a.CampusID,
			AwardID:         a.AwardID.String(),
			AwardName:       a.AwardName,
			AwardType:       a.AwardType,
			IsActive:        a.IsActive,
			Description:     a.Description,
			TemplateFileURL: a.TemplateFileURL,
			RequirementJSON: a.RequirementJSON,
			PeriodID:        a.PeriodID.String(),
			Campus: responses.CampusResponse{
				CampusID:   a.CampusID,
				CampusName: formatCampusName(a.CampusID, a.Campus.CampusName),
			},
		})
	}

	return responses.PeriodDetailResponse{
		PeriodID:     p.PeriodID.String(),
		AcademicYear: p.AcademicYear,
		Semester:     p.Semester,
		PeriodStart:  p.PeriodStart.Format(time.RFC3339),
		PeriodEnd:    p.PeriodEnd.Format(time.RFC3339),
		CampusID:     p.CampusID,
		Campus: responses.CampusResponse{
			CampusID:   p.CampusID,
			CampusName: formatCampusName(p.CampusID, p.Campus.CampusName),
		},
		CommitteeFileURL: p.CommitteeFileURL,
		PresidentFileURL: p.PresidentFileURL,
	}
}

func formatCampusName(id int, name string) string {
	if id == 0 {
		return "ทุกวิทยาเขต"
	}
	return name
}

func MapToAnnouncementResponse(a *models.Announcement) *responses.AnnouncementResponse {
	campusName := a.Campus.CampusName
	if a.CampusID == 0 {
		campusName = "ส่วนกลาง (มหาวิทยาลัย)"
	}

	return &responses.AnnouncementResponse{
		AnnouncementID: a.AnnouncementID.String(),
		Title:          a.Title,
		Description:    a.Description,
		IsActive:       a.IsActive,
		CampusName:     campusName,
		CreatedAt:      a.CreatedAt.Format(time.RFC3339),
	}
}

func MapToPeriodResponse(p *models.Period) responses.PeriodResponse {
	return responses.PeriodResponse{
		PeriodID:     p.PeriodID.String(),
		AcademicYear: p.AcademicYear,
		Semester:     p.Semester,
		StartDate:    p.PeriodStart.Format(time.RFC3339),
		EndDate:      p.PeriodEnd.Format(time.RFC3339),
		IsActive:     p.IsActive,
	}
}

func MapToRequestDetailResponseByID(
    r *models.Request, 
    campusName string, 
    facultyName *string, 
    deptName *string,
) *responses.RequestDetailResponseByID {
    attachments := make([]responses.AttachmentResponse, 0)
    for _, att := range r.Attachments {
        attachments = append(attachments, responses.AttachmentResponse{
            AttachmentID: att.AttachmentID.String(),
            FileURL:      att.FileURL,
            Label:        att.Label,
        })
    }

    return &responses.RequestDetailResponseByID{
        RequestID:      r.RequestID.String(),
        CampusID:       r.CampusID,
        AwardID:        r.AwardID.String(),
        AwardName:      r.Award.AwardName,
        AcademicYear:   r.Award.Period.AcademicYear,
        Semester:       r.Award.Period.Semester,
        Status:         string(r.Status),
        CreatedAt:      r.CreatedAt.Format("02 Jan 2006 15:04"),
		Username:       r.Owner.Username,
        Prefix:         r.Owner.Prefix,
        Fname:          r.Owner.Fname,
        Lname:          r.Owner.Lname,
        Email:          r.Owner.Email,
        CampusName:     campusName,
        FacultyName:    facultyName,
        DepartmentName: deptName,
        
        Attachments:    attachments,
    }
}