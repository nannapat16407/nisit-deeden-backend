package rest

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	useCase *usecases.UserUseCase
}

func ProvideUserHandler(useCase *usecases.UserUseCase) *UserHandler {
	return &UserHandler{useCase: useCase}
}

// POST /admin/users
func (h *UserHandler) AdminCreateUser(c *fiber.Ctx) error {
    var req requests.CreateUserRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
    }

    if err := h.useCase.AdminCreateUser(c.Context(), req); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(201).JSON(fiber.Map{"message": "User created by Admin successfully"})
}

// GET /admin/users
func (h *UserHandler) AdminGetAllUsers(c *fiber.Ctx) error {
    users, err := h.useCase.AdminGetAllUsers(c.Context())
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(users)
}

// GET /admin/users/:id
func (h *UserHandler) AdminGetUser(c *fiber.Ctx) error {
    id, _ := uuid.Parse(c.Params("id"))
    user, err := h.useCase.AdminGetUser(c.Context(), id)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "User not found"})
    }
    return c.JSON(user)
}

// PUT /admin/users/:id
func (h *UserHandler) AdminUpdateUser(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	
	req := new(requests.AdminUpdateUserRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input format"})
	}

	user := &models.User{
		UserID:                 id,
		Fname:                  req.Fname,
		Lname:                  req.Lname,
		Email:                  req.Email,
		AssociatedDepartmentID: req.AssociatedDepartmentID,
		RoleID:                 req.RoleID,
		AuthProvider:           req.AuthProvider,
		ProfileURL:             req.ProfileURL,
	}

	if err := h.useCase.AdminUpdateUser(c.Context(), user); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "User updated successfully"})
}

// DELETE /admin/users/:id
func (h *UserHandler) AdminDeleteUser(c *fiber.Ctx) error {
    id, _ := uuid.Parse(c.Params("id"))
    if err := h.useCase.AdminDeleteUser(c.Context(), id); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(200).JSON(fiber.Map{"message": "User deleted successfully"})
}