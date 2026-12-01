package models

import "time"

// CallerAddressProof is a single-use proof of the caller's address, claimed once by its nonce until it expires.
type CallerAddressProof struct {
	Nonce     string
	ExpiresAt time.Time
}
