package models

import (
	"time"

	"github.com/google/uuid"
)

var (
	Deposit  = "DEPOSIT"
	Withdraw = "WITHDRAW"
)

type Base struct {
	UUID      uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"uuid"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

type Wallet struct {
	Amount float64 `gorm:"type:decimal(19,2)" json:"amount"`

	Base
}

type Transaction struct {
	WalletUUID uuid.UUID `gorm:"type:wallet_uuid;not_null" json:"wallet_uuid"`

	Base
}
