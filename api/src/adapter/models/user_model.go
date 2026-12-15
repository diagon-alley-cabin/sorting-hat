package models

import (
	"strings"

	"gorm.io/gorm"
)

type UserModel struct {
	gorm.Model

	Username       string
	HashedPassword string
	DisplayName    string
}

func (*UserModel) TableName() string {
	return "users"
}

func (m *UserModel) BeforeSave(_ *gorm.DB) error {
	m.Username = strings.ToLower(strings.TrimSpace(m.Username))
	return nil
}
