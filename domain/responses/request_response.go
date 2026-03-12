package responses

import (
	"time"
)

type RequestDetailResponse struct {
    RequestID     string         `json:"request_id"`
    AwardName     string         `json:"award_name"`
    AcademicYear  int            `json:"academic_year"`
    Semester      int            `json:"semester"`
    CampusName    string         `json:"campus_name"`
    Status        string         `json:"status"`
    StatusThai    string         `json:"status_thai"`
    CreatedAt     time.Time      `json:"created_at"`
    StudentName   string         `json:"student_name"`
    Logs          []TimelineLog  `json:"logs"`
}

type TimelineLog struct {
    Action       string    `json:"action"`
    Comment      string    `json:"comment"`
    ApproverName string    `json:"approver_name"`
    Timestamp    time.Time `json:"timestamp"`
}

type DepartmentRequestResponse struct {
    RequestID    string    `json:"request_id"`
    StudentID    string    `json:"student_id"`
    StudentName  string    `json:"student_name"`
    AwardName    string    `json:"award_name"`
    AcademicYear int       `json:"academic_year"`
    Semester     int       `json:"semester"`
    Status       string    `json:"status"`
    StatusThai   string    `json:"status_thai"`
    CreatedAt    time.Time `json:"created_at"`
}

type FacultyRequestResponse struct {
    RequestID    string    `json:"request_id"`
    StudentID    string    `json:"student_id"`
    StudentName  string    `json:"student_name"`
    AwardName    string    `json:"award_name"`
    AcademicYear int       `json:"academic_year"`
    Semester     int       `json:"semester"`
    Status       string    `json:"status"`
    StatusThai   string    `json:"status_thai"`
    CreatedAt    time.Time `json:"created_at"`
}

type RequestDetailResponseByID struct {
	RequestID    string               `json:"request_id"`
	CampusID     int                  `json:"campus_id"`
	AwardID      string               `json:"award_id"`
	AwardName    string               `json:"award_name"`
	AcademicYear int                  `json:"academic_year"`
	Semester     int                  `json:"semester"`
	Status       string               `json:"status"`
	CreatedAt    string               `json:"created_at"`
    Username     string               `json:"username"`
    Prefix         string               `json:"prefix"`
    Fname          string               `json:"fname"`
    Lname          string               `json:"lname"`
    Email          string               `json:"email"`
    CampusName     string               `json:"campus_name"`
    FacultyName    *string              `json:"faculty_name"`
    DepartmentName *string              `json:"department_name"`
	Attachments  []AttachmentResponse `json:"attachments"`
}

type AllRequestResponse struct {
    RequestID      string `json:"request_id"`
    StudentName    string `json:"student_name"`
    AwardName      string `json:"award_name"`
    Status         string `json:"status"`
    CampusName     string `json:"campus_name"`
    FacultyName    string `json:"faculty_name"`
    CreatedAt      string `json:"created_at"`
}