
package models

import (
	"time"
)

type VolumeComment struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"uniqueIndex:idx_user_vol;not null" json:"user_id"`
	VolID     uint64    `gorm:"uniqueIndex:idx_user_vol;index:idx_vol_user;not null" json:"vol_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relasi
	User   User   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
	Volume Volume `gorm:"foreignKey:VolID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"volume,omitempty"`
}

func (VolumeComment) TableName() string {
	return "volume_comment" // Menggunakan plural (jamak)
}