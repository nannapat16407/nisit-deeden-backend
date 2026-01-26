package models

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- User & Organization ---

type Department struct {
	DepartmentID   uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	DepartmentName string    `gorm:"type:varchar(100);unique;not null"`
	Description    string    `gorm:"type:text"`
}

type DepartmentRole struct {
	RoleID       uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	DepartmentID uuid.UUID  `gorm:"type:uuid;primaryKey"`
	Department   Department `gorm:"foreignKey:DepartmentID" json:"-"`
	RoleName     string     `gorm:"type:varchar(255);not null"`
	IsApprover   bool       `gorm:"default:false"`
}

type User struct {
	UserID                 uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Fname                  string         `gorm:"type:varchar(100);not null"`
	Lname                  string         `gorm:"type:varchar(100);not null"`
	Email                  string         `gorm:"type:varchar(255);unique;not null"`
	PasswordHash           string         `gorm:"type:varchar(255)"`
	ProfileURL             string         `gorm:"type:varchar(500)"`
	AssociatedDepartmentID uuid.UUID      `gorm:"type:uuid;not null"`
	RoleID                 uuid.UUID      `gorm:"type:uuid;not null"`
    Department             Department     `gorm:"foreignKey:AssociatedDepartmentID"` 
	Role                   DepartmentRole `gorm:"foreignKey:RoleID,AssociatedDepartmentID;references:RoleID,DepartmentID"`
	AuthProvider           string         `gorm:"type:varchar(50)"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeletedAt              gorm.DeletedAt `gorm:"index"`
}

// --- Workflow & Awards ---

type AwardType struct {
	AwardTypeID uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	AwardName   string    `gorm:"type:varchar(255);not null"`
}

type WorkFlow struct {
	AwardTypeID uuid.UUID `gorm:"type:uuid;primaryKey"`
	FlowOrder   int       `gorm:"primaryKey"`
	FlowName    string    `gorm:"type:varchar(255);not null"`
}

type WorkFlowApprover struct {
	AwardTypeID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	FlowOrder      int       `gorm:"primaryKey"`
	DepartmentID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoleID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	NumberApprover int       `gorm:"default:1"`
}

// --- Request & Documentation ---

type Request struct {
	RequestID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	RequestAwardType uuid.UUID `gorm:"type:uuid;not null"`
	RequestOwner     uuid.UUID `gorm:"type:uuid;not null"`
	CurrentWorkflow  int       `gorm:"default:0"`
	IsComplete       bool      `gorm:"default:false"`
	CreatedAt        time.Time `gorm:"default:now()"`
}

type RequestDocument struct {
	ReqID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	ReqDocID       uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ReqDocTypeName string    `gorm:"type:varchar(255);not null"`
	ReqDocFileType string    `gorm:"type:varchar(255);not null"`
	ReqDocumentURL string    `gorm:"column:req_document"`
}

type Document struct {
	AwardTypeID uuid.UUID `gorm:"type:uuid;primaryKey"`
	FlowOrder   int       `gorm:"primaryKey"`
	DocTypeID   uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	DocTypeName string    `gorm:"type:varchar(255);not null"`
	DocFileType string    `gorm:"type:varchar(255);not null"`
}

type RequestApproval struct {
	ReqID                  uuid.UUID `gorm:"type:uuid;primaryKey"`
	ReqApprovalID          uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ReqApprovalFlow        int       `gorm:"primaryKey"`
	ReqApprovalStatus      string    `gorm:"type:varchar(255);not null"`
	ReqApprovalDescription string    `gorm:"type:text"`
	CreatedAt              time.Time `gorm:"default:now()"`
}