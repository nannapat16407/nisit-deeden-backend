package psql

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func ProvideUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CREATE
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// READ (One)
func (r *UserRepository) GetByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	return &user, err
}

// READ (All)
func (r *UserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).Find(&users).Error
	return users, err
}

// UPDATE
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// DELETE
func (r *UserRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.User{}, id).Error
}

// AdminGetAllUsers
func (r *UserRepository) AdminGetAllUsers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).
		Preload("Role").
		Find(&users).Error
	return users, err
}

// AdminGetUserByID
func (r *UserRepository) AdminGetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Role").
		First(&user, "user_id = ?", id).Error
	return &user, err
}

// AdminUpdateUser
func (r *UserRepository) AdminUpdateUser(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Model(user).
		Select("Fname", "Lname", "Email", "AssociatedDepartmentID", "RoleID", "AuthProvider", "ProfileURL").
		Updates(user).Error
}

// AdminDeleteUser (Soft Delete)
func (r *UserRepository) AdminDeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.User{}, "user_id = ?", id).Error
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) ExistsByUsernameOrEmail(ctx context.Context, username, email string) (bool, error) {
    var count int64
    err := r.db.WithContext(ctx).Model(&models.User{}).
        Where("username = ? OR email = ?", username, email).
        Count(&count).Error
    return count > 0, err
}

func (r *UserRepository) GetCampusIDByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
    var result struct {
        CampusID int
    }

    err := r.db.WithContext(ctx).Table("\"User\"").
        Select("\"Faculty\".campus_id").
        Joins("JOIN \"Department\" ON \"Department\".department_id = CAST(\"User\".ref_id AS BIGINT)").
        Joins("JOIN \"Faculty\" ON \"Faculty\".faculty_id = \"Department\".faculty_id").
        Where("\"User\".user_id = ?", userID).
        Scan(&result).Error

    if err != nil {
        return 0, err
    }
    return result.CampusID, nil
}