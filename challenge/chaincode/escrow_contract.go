package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type EscrowContract struct {
	contractapi.Contract
}

type Asset struct {
	ID     string `json:"ID"`
	Owner  string `json:"Owner"`
	Value  string `json:"Value"`
	Status string `json:"Status"`
	Buyer  string `json:"Buyer"`
}

// RegisterAsset creates a new asset
func (s *EscrowContract) RegisterAsset(ctx contractapi.TransactionContextInterface, assetID string, owner string, value string) error {

	// TODO: Check if asset already exists

	// TODO: Create asset with Status = "CREATED"

	// TODO: Save to ledger

	return nil
}

// CreateEscrow locks asset for a buyer
func (s *EscrowContract) CreateEscrow(ctx contractapi.TransactionContextInterface, assetID string, buyer string) error {

	// TODO: Fetch asset from ledger

	// TODO: If not found → return error

	// TODO: If already in escrow → return error

	// TODO: Update:
	// Status = "ESCROW"
	// Buyer = buyer

	// TODO: Save updated asset

	return nil
}

// ReleaseEscrow transfers ownership to buyer
func (s *EscrowContract) ReleaseEscrow(ctx contractapi.TransactionContextInterface, assetID string) error {

	// TODO: Fetch asset

	// TODO: Validate asset exists

	// TODO: Ensure Status == "ESCROW"

	// TODO: Transfer ownership:
	// Owner = Buyer

	// TODO: Update Status = "TRANSFERRED"

	// TODO: Save asset

	return nil
}

// GetAsset returns asset details
func (s *EscrowContract) GetAsset(ctx contractapi.TransactionContextInterface, assetID string) (*Asset, error) {

	// TODO: Fetch asset

	// TODO: Return error if not found

	return nil, nil
}

// AssetExists checks if asset exists
func (s *EscrowContract) AssetExists(ctx contractapi.TransactionContextInterface, assetID string) (bool, error) {

	data, err := ctx.GetStub().GetState(assetID)

	if err != nil {
		return false, err
	}

	return data != nil, nil
}