package repositories

import (
	"context"
	"strings"
	"time"

	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/models"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindByID(ctx context.Context, id uint) (*models.UserModel, error)
	FindByUsername(ctx context.Context, username string) (*models.UserModel, error)
	// UpdatePassword stores a new bcrypt hash and marks when it changed.
	UpdatePassword(ctx context.Context, user *models.UserModel, hashedPassword string, changedAt time.Time) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*models.UserModel, error) {
	var user models.UserModel
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*models.UserModel, error) {
	var user models.UserModel
	err := r.db.WithContext(ctx).
		Where("username = ?", strings.ToLower(strings.TrimSpace(username))).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UpdatePassword(
	ctx context.Context, user *models.UserModel, hashedPassword string, changedAt time.Time,
) error {
	return r.db.WithContext(ctx).Model(user).Updates(map[string]interface{}{
		"hashed_password":     hashedPassword,
		"password_changed_at": changedAt,
	}).Error
}
