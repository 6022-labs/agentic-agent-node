package models

import (
	"math/big"
	"time"

	payment_helpers "github.com/6022-labs/agentic-agent-node/src/agent_payment/helpers"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PaymentReceiveRulePrice is what payers matching AddressPatterns or Collections pay for the rule's token.
type PaymentReceiveRulePrice struct {
	Id                   uuid.UUID          `gorm:"primaryKey;size:36"`
	PaymentReceiveRuleId uuid.UUID          `gorm:"not null;size:36;uniqueIndex:uq_payment_receive_rule_prices_rule_price,priority:1"`
	PaymentReceiveRule   PaymentReceiveRule `gorm:"foreignKey:PaymentReceiveRuleId;references:Id;constraint:OnDelete:CASCADE"`
	// Atomic units; "0" is free and never settles.
	Price           string                              `gorm:"not null;size:78;uniqueIndex:uq_payment_receive_rule_prices_rule_price,priority:2"`
	AddressPatterns []string                            `gorm:"serializer:json;not null"`
	Collections     []PaymentReceiveRulePriceCollection `gorm:"serializer:json;not null"`

	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (PaymentReceiveRulePrice) TableName() string {
	return "payment_receive_rule_prices"
}

// Matches checks AddressPatterns only; Collections need an on-chain read.
func (m *PaymentReceiveRulePrice) Matches(address string) bool {
	return payment_helpers.MatchesAddressPatterns(m.AddressPatterns, address)
}

func (m *PaymentReceiveRulePrice) IsFree() bool {
	value, ok := new(big.Int).SetString(m.Price, 10)
	return ok && value.Sign() == 0
}

func (m *PaymentReceiveRulePrice) BeforeCreate(_ *gorm.DB) error {
	if m.Id == uuid.Nil {
		m.Id = uuid.New()
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	if m.AddressPatterns == nil {
		m.AddressPatterns = []string{}
	}
	if m.Collections == nil {
		m.Collections = []PaymentReceiveRulePriceCollection{}
	}
	return nil
}

func (m *PaymentReceiveRulePrice) BeforeSave(_ *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}
