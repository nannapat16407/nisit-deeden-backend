package requests

type CreateDepartmentRequest struct {
    DepartmentName string `json:"department_name" validate:"required"`
}

type UpdateDepartmentRequest struct {
    DepartmentName *string `json:"department_name,omitempty"`
    IsActive       *bool   `json:"is_active,omitempty"`
}