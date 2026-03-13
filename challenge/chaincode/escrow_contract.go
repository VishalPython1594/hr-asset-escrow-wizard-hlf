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

func (s *EscrowContract) RegisterAsset(ctx contractapi.TransactionContextInterface, assetID string, owner string, value string) error {

	exists, _ := s.AssetExists(ctx, assetID)

	if exists {
		return fmt.Errorf("asset already exists")
	}

	asset := Asset{
		ID:     assetID,
		Owner:  owner,
		Value:  value,
		Status: "CREATED",
	}

	assetJSON, _ := json.Marshal(asset)

	return ctx.GetStub().PutState(assetID, assetJSON)
}

func (s *EscrowContract) CreateEscrow(ctx contractapi.TransactionContextInterface, assetID string, buyer string) error {

	assetJSON, err := ctx.GetStub().GetState(assetID)

	if err != nil || assetJSON == nil {
		return fmt.Errorf("asset not found")
	}

	var asset Asset
	json.Unmarshal(assetJSON, &asset)

	if asset.Status == "ESCROW" {
		return fmt.Errorf("asset already in escrow")
	}

	asset.Status = "ESCROW"
	asset.Buyer = buyer

	updatedJSON, _ := json.Marshal(asset)

	return ctx.GetStub().PutState(assetID, updatedJSON)
}

func (s *EscrowContract) ReleaseEscrow(ctx contractapi.TransactionContextInterface, assetID string) error {

	assetJSON, err := ctx.GetStub().GetState(assetID)

	if err != nil || assetJSON == nil {
		return fmt.Errorf("asset not found")
	}

	var asset Asset
	json.Unmarshal(assetJSON, &asset)

	if asset.Status != "ESCROW" {
		return fmt.Errorf("asset not in escrow")
	}

	asset.Owner = asset.Buyer
	asset.Status = "TRANSFERRED"

	updatedJSON, _ := json.Marshal(asset)

	return ctx.GetStub().PutState(assetID, updatedJSON)
}

func (s *EscrowContract) GetAsset(ctx contractapi.TransactionContextInterface, assetID string) (*Asset, error) {

	assetJSON, err := ctx.GetStub().GetState(assetID)

	if err != nil || assetJSON == nil {
		return nil, fmt.Errorf("asset not found")
	}

	var asset Asset
	json.Unmarshal(assetJSON, &asset)

	return &asset, nil
}

func (s *EscrowContract) AssetExists(ctx contractapi.TransactionContextInterface, assetID string) (bool, error) {

	data, err := ctx.GetStub().GetState(assetID)

	if err != nil {
		return false, err
	}

	return data != nil, nil
}