package models

import "github.com/ethereum/go-ethereum/common"

// AgentCollectionRef names an agent collection by its chain and contract.
type AgentCollectionRef struct {
	ChainId string
	Address common.Address
}
