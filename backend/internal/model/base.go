package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Base 是所有业务模型的公共基类，使用 UUID 作为主键。
type Base struct {
	ID        string         `gorm:"type:text;primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate 在创建记录前自动生成 UUID v7 主键。
func (b *Base) BeforeCreate(_ *gorm.DB) error {
	if b.ID != "" {
		return nil
	}
	uid, err := uuid.NewV7()
	if err != nil {
		return err
	}
	b.ID = uid.String()
	return nil
}
