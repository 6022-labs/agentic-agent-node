package models

import (
	"time"

	"gorm.io/gorm"
)

// PaymentReceiveNonce marks a payer's signature as used; the row is useless once the signature expires.
type PaymentReceiveNonce struct {
	// Lowercased address.
	Payer string `gorm:"primaryKey;not null;size:42"`
	// Decimal, so the hex and decimal spellings of one nonce collide.
	Nonce     string    `gorm:"primaryKey;not null;size:78"`
	ExpiresAt time.Time `gorm:"not null;index:idx_payment_receive_nonces_expires_at"`

	CreatedAt time.Time `gorm:"not null"`
}

func (PaymentReceiveNonce) TableName() string {
	return "payment_receive_nonces"
}

func (m *PaymentReceiveNonce) BeforeCreate(_ *gorm.DB) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	return nil
}
