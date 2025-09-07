package models

import "time"

type Events struct {
	ID          uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64     `gorm:"not null;index" json:"user_id"`
	Title       string     `gorm:"type:varchar(255);not null" json:"title"`
	Description *string    `gorm:"type:text" json:"description,omitempty"`
	Country     string     `gorm:"type:enum('in','uk','usa');default:'in';not null" json:"country"`
	StartTime   time.Time  `gorm:"type:datetime;not null" json:"start_time"`
	EndTime     time.Time  `gorm:"type:datetime;not null" json:"end_time"`
	Capacity    uint       `gorm:"not null" json:"capacity"`
	CreatedAt   *time.Time `gorm:"type:timestamp" json:"created_at,omitempty"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at,omitempty"`
}
