package model

import (
	"time"

	"github.com/google/uuid"
)

type BudgetModel struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	WalletID  *uuid.UUID `gorm:"type:uuid;index"`
	Amount    float64    `gorm:"type:numeric(15,2);not null"`
	Spent     float64    `gorm:"type:numeric(15,2);not null;default:0"`
	Period    string     `gorm:"type:varchar(50);not null"`
	Category  string     `gorm:"type:varchar(50);not null;index"`
	StartDate time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	EndDate   *time.Time `gorm:"type:timestamptz"`
	CreatedAt time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt time.Time  `gorm:"type:timestamptz;not null;default:now()"`
}

func (BudgetModel) TableName() string {
	return "budgets"
}
