package models

type VolumePage struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	UrlImage  string `gorm:"type:varchar(255);not null" json:"url_image"`
	IdVolume  uint64 `gorm:"uniqueIndex:idx_vol_page;not null" json:"id_volume"`
	PageOrder int    `gorm:"uniqueIndex:idx_vol_page;not null" json:"page_order"`
	Volume    Volume `gorm:"foreignKey:VolumeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (VolumePage) TableName() string {
	return "volume_page" // Menggunakan jamak (plural)
}
