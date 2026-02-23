package requests

import (
)

type CreateCampusRequest struct {
	CampusName string `json:"campus_name" binding:"required"`
}

type UpdateCampusRequest struct {
	CampusName string `json:"campus_name,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}