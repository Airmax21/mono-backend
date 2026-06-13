package model

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type TxType string
type TxSource string
type TxStatus string

const (
	TypeIncome       TxType   = "INCOME"
	TypeExpense      TxType   = "EXPENSE"
	SourceManual     TxSource = "MANUAL"
	SourceEStatement TxSource = "ESTATEMENT"
	StatusPending    TxStatus = "PENDING"
	StatusReconciled TxStatus = "RECONCILED"
)

func (t *TxType) Scan(value interface{}) error {
	if value == nil {
		*t = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*t = TxType(v)
	case string:
		*t = TxType(v)
	default:
		*t = TxType(fmt.Sprintf("%v", v))
	}
	return nil
}
func (t TxType) Value() (driver.Value, error)  { return string(t), nil }

func (t *TxSource) Scan(value interface{}) error {
	if value == nil {
		*t = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*t = TxSource(v)
	case string:
		*t = TxSource(v)
	default:
		*t = TxSource(fmt.Sprintf("%v", v))
	}
	return nil
}
func (t TxSource) Value() (driver.Value, error)  { return string(t), nil }

func (t *TxStatus) Scan(value interface{}) error {
	if value == nil {
		*t = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*t = TxStatus(v)
	case string:
		*t = TxStatus(v)
	default:
		*t = TxStatus(fmt.Sprintf("%v", v))
	}
	return nil
}
func (t TxStatus) Value() (driver.Value, error)  { return string(t), nil }

type TransactionModel struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index"`
	WalletID      uuid.UUID  `gorm:"type:uuid;not null;index"`
	Amount        float64    `gorm:"type:numeric(15,2);not null"`
	Category      string     `gorm:"type:varchar(50);not null;index"`
	Description   string     `gorm:"type:text;not null"`
	TxType        TxType     `gorm:"type:transaction_type;not null"`
	Source        TxSource   `gorm:"type:transaction_source;not null;default:'MANUAL'"`
	Status        TxStatus   `gorm:"type:transaction_status;not null;default:'PENDING';index:idx_status_date,priority:1"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;not null;default:now();index:idx_status_date,priority:2"`
	ClearedAt     *time.Time `gorm:"type:timestamptz"`
	BankReference *string    `gorm:"type:varchar(255)"`
}

func (TransactionModel) TableName() string {
	return  "transactions"
}