package rest

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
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
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req requests.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	userResp, err := h.useCase.CreateUser(c.Context(), req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(userResp)
}

// GET /admin/users
func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	users, err := h.useCase.GetAllUsers(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(users)
}

// GET /admin/users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid UUID format"})
	}

	user, err := h.useCase.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}
	return c.JSON(user)
}

// PUT /admin/users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid UUID format"})
	}
	
	req := new(requests.AdminUpdateUserRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input format"})
	}

	user := &models.User{
		UserID:      id,
		Username:    req.Username,
		Prefix:      req.Prefix,
		Fname:       req.Fname,
		Lname:       req.Lname,
		Email:       req.Email,
		DateOfBirth: req.DateOfBirth,
		RefType:     models.RefType(req.RefType),
		RefID:       req.RefID,
		RoleID:      req.RoleID,
	}

    if req.ProfileURL != "" {
        user.ProfileURL = &req.ProfileURL
    }

	if err := h.useCase.UpdateUser(c.Context(), user); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "User updated successfully"})
}

// DELETE /admin/users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid UUID format"})
	}

	if err := h.useCase.DeleteUser(c.Context(), id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(200).JSON(fiber.Map{"message": "User deleted successfully"})
}

// DeleteUser: DELETE /api/admin/user/:userID
func (h *AdminHandler) DeleteUser(c *fiber.Ctx) error {
    userID, err := uuid.Parse(c.Params("userID"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "User ID ไม่ถูกต้อง"})
    }

    if err := h.useCase.DeleteUser(c.UserContext(), userID); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(204).Send(nil)
}

// GET /users/profile
func (h *UserHandler) GetUserProfile(c *fiber.Ctx) error {
	userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }
	profile, err := h.useCase.GetUserProfile(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(profile)
}

func (h *UserHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	val := c.Locals("user_id")
	if val == nil {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "User context not found")
	}

	switch v := val.(type) {
	case string:
		id, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "Invalid User ID format")
		}
		return id, nil
	case uuid.UUID:
		return v, nil
	default:
		return uuid.Nil, fiber.NewError(fiber.StatusInternalServerError, "Invalid User ID type")
	}
}