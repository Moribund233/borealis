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

// BeforeCreate 在插入前补上 UUID v7 主键，调用方显式给了 ID 就原样保留。
//
// 用 v7 而不是 v4 是因为它按时间递增，主键顺序近似插入顺序，索引写入更局部。
// 生成失败（时钟/随机源异常）会直接让本次创建失败，不会退回空 ID。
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
