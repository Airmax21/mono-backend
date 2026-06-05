package model

import (
	"time"

	"github.com/google/uuid"
)

type ChatSessionModel struct {
	ID        uuid.UUID          `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID          `gorm:"type:uuid;not null;index"`
	Title     string             `gorm:"type:varchar(255);not null"`
	CreatedAt time.Time          `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt time.Time          `gorm:"type:timestamptz;not null;default:now()"`
	Messages  []ChatMessageModel `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
}

func (ChatSessionModel) TableName() string {
	return "chat_sessions"
}

type ChatMessageModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	SessionID uuid.UUID `gorm:"type:uuid;not null;index"`
	Role      string    `gorm:"type:varchar(20);not null"` // user, assistant, system
	Content   string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (ChatMessageModel) TableName() string {
	return "chat_messages"
}
