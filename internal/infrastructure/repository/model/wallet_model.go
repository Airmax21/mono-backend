package model

import (
	"time"

	"github.com/google/uuid"
)

type WalletModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Name      string    `gorm:"type:varchar(100);not null"`
	Balance   float64   `gorm:"type:numeric(15,2);not null;default:0"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (WalletModel) TableName() string {
	return "wallets"
}
