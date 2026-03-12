package psql

import (
	"context"
	"fmt"
	"strconv"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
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
func (r *UserRepository) Update(ctx context.Context, userID uuid.UUID, updates interface{}) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("user_id = ?", userID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// DELETE
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
    result := r.db.WithContext(ctx).Where("user_id = ?", id).Delete(&models.User{})
    
    if result.Error != nil {
        return result.Error
    }
    if result.RowsAffected == 0 {
        return gorm.ErrRecordNotFound
    }
    return nil
}

func (r *UserRepository) GetAllUsers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).
		Preload("Role").
		Find(&users).Error
	return users, err
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Role").
		First(&user, "user_id = ?", id).Error
	return &user, err
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Model(user).
		Select("Fname", "Lname", "Email", "AssociatedDepartmentID", "RoleID", "AuthProvider", "ProfileURL").
		Updates(user).Error
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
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
    var refID string

    err := r.db.WithContext(ctx).Table("\"User\"").
        Select("ref_id").
        Where("user_id = ?", userID).
        Scan(&refID).Error

    if err != nil {
        return 0, err
    }

    if len(refID) > 0 {
        campusID, err := strconv.Atoi(string(refID[0])) 
        if err != nil {
            return 0, fmt.Errorf("รูปแบบรหัสอ้างอิงไม่ถูกต้อง: %s", refID)
        }
        return campusID, nil
    }

    return 0, fmt.Errorf("ไม่พบรหัสอ้างอิงสำหรับผู้ใช้งานรายนี้")
}

func (r *UserRepository) FindAll(ctx context.Context, offset, limit int, refIDFilter string) ([]*models.User, int64, error) {
    var users []*models.User
    var total int64
    
    query := r.db.WithContext(ctx).Model(&models.User{}).Preload("Role")

    if refIDFilter != "" {
        query = query.Where("ref_id LIKE ?", refIDFilter+"%")
    }

    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    err := query.Offset(offset).Limit(limit).Find(&users).Error
    return users, total, err
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
    var user models.User
    err := r.db.WithContext(ctx).Preload("Role").First(&user, "user_id = ?", id).Error
    return &user, err
}