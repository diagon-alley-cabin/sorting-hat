package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserModel struct {
	gorm.Model

	Username       string
	HashedPassword string
	DisplayName    string
	// PasswordChangedAt invalidates refresh tokens issued before it.
	PasswordChangedAt *time.Time
}

func (*UserModel) TableName() string {
	return "users"
}

func (m *UserModel) BeforeSave(_ *gorm.DB) error {
	m.Username = strings.ToLower(strings.TrimSpace(m.Username))
	return nil
}
