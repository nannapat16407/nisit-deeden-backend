package models

import (
	"time"

	"github.com/google/uuid"
)

// --- Enums ---

type RefType string

const (
	RefCampus     RefType = "CAMPUS"
	RefFaculty    RefType = "FACULTY"
	RefDepartment RefType = "DEPARTMENT"
)

type RequestStatus string

const (
	StatusPendingHead      RequestStatus = "PENDING_HEAD"
	StatusPendingViceDean  RequestStatus = "PENDING_VICEDEAN"
	StatusPendingDean      RequestStatus = "PENDING_DEAN"
	StatusPendingSD        RequestStatus = "PENDING_SD"
	StatusPendingCommittee RequestStatus = "PENDING_COMMITTEE"
	StatusPendingPresident RequestStatus = "PENDING_PRESIDENT"
	StatusNeedsDocs        RequestStatus = "NEEDS_DOCS"
	StatusRejectedHead     RequestStatus = "REJECTED_BY_HEAD"
	StatusRejectedViceDean RequestStatus = "REJECTED_BY_VICEDEAN"
	StatusRejectedDean     RequestStatus = "REJECTED_BY_DEAN"
	StatusRejectedCommittee     RequestStatus = "REJECTED_BY_COMMITTEE"
	StatusCompleted        RequestStatus = "COMPLETED"
)

// --- Models ---

type Campus struct {
	CampusID   int    `gorm:"column:campus_id;primaryKey"`
	CampusName string `gorm:"column:campus_name;not null"`
	IsActive   bool   `gorm:"column:is_active"`
}

func (Campus) TableName() string { return "Campus" }

type Period struct {
	PeriodID     uuid.UUID `gorm:"column:period_id;type:uuid;primaryKey" json:"period_id"`
	AcademicYear int       `gorm:"column:academic_year" json:"academic_year"`
	Semester     int       `gorm:"column:semester" json:"semester"`
	PeriodStart  time.Time `gorm:"column:period_start" json:"period_start"`
	PeriodEnd    time.Time `gorm:"column:period_end" json:"period_end"`
	CampusID     int       `gorm:"column:campus_id" json:"campus_id"`
	Campus       Campus    `gorm:"foreignKey:CampusID;references:CampusID" json:"campus"`
	CommitteeFileURL string    `gorm:"column:committee_file_url" json:"committee_file_url"`
	PresidentFileURL   string    `gorm:"column:president_file_url" json:"president_file_url"`
	Awards       []Award   `gorm:"foreignKey:PeriodID"`
	IsActive     bool      `gorm:"column:is_active" json:"is_active"`
}

func (Period) TableName() string { return "Period" }

type Faculty struct {
	CampusID    int    `gorm:"column:campus_id;primaryKey"`
	FacultyID   int    `gorm:"column:faculty_id;primaryKey"`
	FacultyName string `gorm:"column:faculty_name"`
	Campus      Campus `gorm:"foreignKey:CampusID;references:CampusID"`
	IsActive    bool   `gorm:"column:is_active"`
}

func (Faculty) TableName() string { return "Faculty" }

type Department struct {
	FacultyID      int     `gorm:"column:faculty_id;primaryKey"`
	DepartmentID   int     `gorm:"column:department_id;primaryKey"`
	RefID          string  `gorm:"column:ref_id;index"`
	DepartmentName string  `gorm:"column:department_name"`
	Faculty        Faculty `gorm:"foreignKey:FacultyID;references:FacultyID"`
	IsActive       bool    `gorm:"column:is_active"`
}

func (Department) TableName() string { return "Department" }

type Role struct {
	RefType  RefType   `gorm:"column:ref_type;primaryKey"`
	RefID    string       `gorm:"column:ref_id;primaryKey"`
	RoleID   uuid.UUID `gorm:"column:role_id;type:uuid;primaryKey"`
	RoleName string    `gorm:"column:role_name"`
}

func (Role) TableName() string { return "Role" }

type User struct {
	UserID       uuid.UUID `gorm:"column:user_id;type:uuid;primaryKey" json:"user_id"`
	RefType      RefType   `gorm:"column:ref_type;type:ref_type" json:"ref_type"`
	RoleID       uuid.UUID `gorm:"column:role_id;type:uuid" json:"role_id"`
	RefID        string    `gorm:"column:ref_id" json:"ref_id"`
	Username     string    `gorm:"column:username;not null" json:"username"`
	Password     string    `gorm:"column:password;not null" json:"-"`
	AuthProvider string    `gorm:"column:auth_provider" json:"auth_provider"`
	Prefix       string    `gorm:"column:prefix;not null" json:"prefix"`
	Fname        string    `gorm:"column:fname;not null" json:"fname"`
	Lname        string    `gorm:"column:lname;not null" json:"lname"`
	Email        string    `gorm:"column:email;not null" json:"email"`
	DateOfBirth  time.Time `gorm:"column:date_of_birth;type:date;not null" json:"date_of_birth"`
	ProfileURL   *string   `gorm:"column:profile_url" json:"profile_url"`
	Role         Role      `gorm:"foreignKey:RoleID;references:RoleID" json:"role"`
}

func (User) TableName() string { return "User" }

type Award struct {
	CampusID        int       `gorm:"column:campus_id;primaryKey" json:"campus_id"`
	AwardID         uuid.UUID `gorm:"column:award_id;type:uuid;primaryKey" json:"award_id"`
	AwardType       string    `gorm:"column:award_type" json:"award_type"`
	AwardName       string    `gorm:"column:award_name" json:"award_name"`
	IsActive        bool      `gorm:"column:is_active" json:"is_active"`
	Description     string    `gorm:"column:description" json:"description"`
	TemplateFileURL string    `gorm:"column:template_file_url" json:"template_file_url"`
	RequirementJSON string    `gorm:"column:requirement_json" json:"requirement_json"`
	PeriodID        uuid.UUID `gorm:"column:period_id;type:uuid" json:"period_id"`
	Campus          Campus    `gorm:"foreignKey:CampusID;references:CampusID" json:"campus"`
	Period          Period    `gorm:"foreignKey:PeriodID;references:PeriodID" json:"period"`
	Requests        []Request `gorm:"foreignKey:AwardID,CampusID;references:AwardID,CampusID"`
}

func (Award) TableName() string { return "Award" }

type Request struct {
	RequestID    uuid.UUID     `gorm:"column:request_id;type:uuid;primaryKey"`
	CampusID     int           `gorm:"column:campus_id"`
	Campus       Campus        `gorm:"foreignKey:CampusID;references:CampusID"`
	RequestOwner uuid.UUID     `gorm:"column:request_owner;type:uuid"`
	CreatedAt    time.Time     `gorm:"column:created_at"`
	AwardID      uuid.UUID     `gorm:"column:award_id;type:uuid"`
	Status       RequestStatus `gorm:"column:status;type:request_status" json:"status"`
	Owner        User          `gorm:"foreignKey:RequestOwner;references:UserID"`
	Award        Award         `gorm:"foreignKey:AwardID,CampusID;references:AwardID,CampusID"`
	Attachments  []Attachment  `gorm:"foreignKey:RequestID;references:RequestID"`
	Logs         []ApproveLog  `gorm:"foreignKey:RequestID;references:RequestID" json:"logs"`
}

func (Request) TableName() string { return "Request" }

type Attachment struct {
	RequestID    uuid.UUID `gorm:"column:request_id;type:uuid;primaryKey"`
	AttachmentID uuid.UUID `gorm:"column:attachment_id;type:uuid;primaryKey"`
	FileType     string    `gorm:"column:file_type"`
	FileURL      string    `gorm:"column:file_url"`
	Label 	     string    `gorm:"column:label"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (Attachment) TableName() string { return "Attachment" }

type ApproveLog struct {
	ApproveID  uuid.UUID     `gorm:"column:approve_id;type:uuid;primaryKey"`
	ApproverID uuid.UUID     `gorm:"column:approver_id;type:uuid"`
	RequestID  uuid.UUID     `gorm:"column:request_id;type:uuid"`
	Status     RequestStatus `gorm:"column:status;type:request_status" json:"status"`
	Comment    string        `gorm:"column:comment" json:"comment"`
	Time       time.Time     `gorm:"column:time"`
	Request    Request       `gorm:"foreignKey:RequestID;references:RequestID"`
	Approver   User          `gorm:"foreignKey:ApproverID;references:UserID"`
}

func (ApproveLog) TableName() string { return "ApproveLog" }

type Announcement struct {
	AnnouncementID uuid.UUID `gorm:"column:announcement_id;type:uuid;primaryKey"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	IsActive       bool      `gorm:"column:is_active"`
	Title 		   string    `gorm:"column:title"`
	Description    string    `gorm:"column:description"`
	CampusID       int       `gorm:"column:campus_id"` 
    Campus         Campus    `gorm:"foreignKey:CampusID;references:CampusID"`
}

func (Announcement) TableName() string { return "Announcement" }