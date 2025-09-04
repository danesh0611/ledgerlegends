// SPDX-License-Identifier: Apache-2.0
package main

import (
	"encoding/json"
	"fmt"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// Data models for each stakeholder

type FarmerInput struct {
	CropType      string    `json:"cropType"`
	Variety       string    `json:"variety"`
	Quantity      float64   `json:"quantity"`
	HarvestDate   string    `json:"harvestDate"`
	Location      string    `json:"location"`
	BatchID       string    `json:"batchId"`
	FarmingMethod string    `json:"farmingMethod"`
	PesticideLog  string    `json:"pesticideLog"`
	Certificates  []string  `json:"certificates"`
	PhotoURL      string    `json:"photoUrl"`
}

type DistributorInput struct {
	BatchID         string  `json:"batchId"`
	Quantity        float64 `json:"quantity"`
	PurchasePrice   float64 `json:"purchasePrice"`
	TransportDate   string  `json:"transportDate"`
	Destination     string  `json:"destination"`
	CarrierID       string  `json:"carrierId"`
	GPS             string  `json:"gps,omitempty"`
	TempLog         string  `json:"tempLog,omitempty"`
	WarehouseLog    string  `json:"warehouseLog,omitempty"`
}

type RetailerInput struct {
	BatchID         string  `json:"batchId"`
	Quantity        float64 `json:"quantity"`
	PurchasePrice   float64 `json:"purchasePrice"`
	StockArrival    string  `json:"stockArrival"`
	ConsumerPrice   float64 `json:"consumerPrice"`
	ExpiryDate      string  `json:"expiryDate,omitempty"`
	StoreLocation   string  `json:"storeLocation,omitempty"`
	Promotions      string  `json:"promotions,omitempty"`
}

type ConsumerInput struct {
	BatchID         string  `json:"batchId"`
	Feedback        string  `json:"feedback,omitempty"`
	IssueReport     string  `json:"issueReport,omitempty"`
	LoyaltyClaim    bool    `json:"loyaltyClaim,omitempty"`
}

// Main batch record

type ProduceBatch struct {
	BatchID      string            `json:"batchId"`
	Farmer       *FarmerInput      `json:"farmer"`
	Distributor  *DistributorInput `json:"distributor"`
	Retailer     *RetailerInput    `json:"retailer"`
	Consumer     *ConsumerInput    `json:"consumer"`
	History      []string          `json:"history"`
}

// Smart contract

type ProduceChaincode struct {
	contractapi.Contract
}

// Farmer adds batch
func (pc *ProduceChaincode) AddFarmerBatch(ctx contractapi.TransactionContextInterface, inputJSON string) error {
	var input FarmerInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return fmt.Errorf("invalid input: %v", err)
	}
	
	// Validate required fields
	if input.BatchID == "" || input.CropType == "" || input.Variety == "" || 
	   input.HarvestDate == "" || input.Location == "" || input.Quantity <= 0 {
		return fmt.Errorf("missing required fields")
	}
	
	// Initialize empty fields
	if input.Certificates == nil {
		input.Certificates = []string{}
	}
	if input.FarmingMethod == "" {
		input.FarmingMethod = ""
	}
	if input.PesticideLog == "" {
		input.PesticideLog = ""
	}
	if input.PhotoURL == "" {
		input.PhotoURL = ""
	}
	
	batch := ProduceBatch{
		BatchID: input.BatchID,
		Farmer: &input,
		Distributor: &DistributorInput{BatchID: input.BatchID},
		Retailer: &RetailerInput{BatchID: input.BatchID},
		Consumer: &ConsumerInput{BatchID: input.BatchID},
		History: []string{"Farmer added batch"},
	}
	batchBytes, _ := json.Marshal(batch)
	return ctx.GetStub().PutState(input.BatchID, batchBytes)
}

// Distributor receives batch
func (pc *ProduceChaincode) DistributorReceive(ctx contractapi.TransactionContextInterface, inputJSON string) error {
	var input DistributorInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return fmt.Errorf("invalid input: %v", err)
	}
	batchBytes, err := ctx.GetStub().GetState(input.BatchID)
	if err != nil || batchBytes == nil {
		return fmt.Errorf("batch not found")
	}
	var batch ProduceBatch
	json.Unmarshal(batchBytes, &batch)
	batch.Distributor = &input
	batch.History = append(batch.History, "Distributor received batch")
	batchBytes, _ = json.Marshal(batch)
	return ctx.GetStub().PutState(input.BatchID, batchBytes)
}

// Retailer receives batch
func (pc *ProduceChaincode) RetailerReceive(ctx contractapi.TransactionContextInterface, inputJSON string) error {
	var input RetailerInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return fmt.Errorf("invalid input: %v", err)
	}
	batchBytes, err := ctx.GetStub().GetState(input.BatchID)
	if err != nil || batchBytes == nil {
		return fmt.Errorf("batch not found")
	}
	var batch ProduceBatch
	json.Unmarshal(batchBytes, &batch)
	batch.Retailer = &input
	batch.History = append(batch.History, "Retailer received batch")
	batchBytes, _ = json.Marshal(batch)
	return ctx.GetStub().PutState(input.BatchID, batchBytes)
}

// Consumer scans QR
func (pc *ProduceChaincode) ConsumerScan(ctx contractapi.TransactionContextInterface, inputJSON string) error {
	var input ConsumerInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return fmt.Errorf("invalid input: %v", err)
	}
	batchBytes, err := ctx.GetStub().GetState(input.BatchID)
	if err != nil || batchBytes == nil {
		return fmt.Errorf("batch not found")
	}
	var batch ProduceBatch
	json.Unmarshal(batchBytes, &batch)
	batch.Consumer = &input
	batch.History = append(batch.History, "Consumer scanned QR")
	batchBytes, _ = json.Marshal(batch)
	return ctx.GetStub().PutState(input.BatchID, batchBytes)
}

// Get batch history for QR code scan
func (pc *ProduceChaincode) GetBatchHistory(ctx contractapi.TransactionContextInterface, batchId string) (*ProduceBatch, error) {
	batchBytes, err := ctx.GetStub().GetState(batchId)
	if err != nil || batchBytes == nil {
		return nil, fmt.Errorf("batch not found")
	}
	
	var batch ProduceBatch
	if err := json.Unmarshal(batchBytes, &batch); err != nil {
		return nil, fmt.Errorf("error unmarshaling batch: %v", err)
	}
	
	// Ensure the batch has all required components initialized
	if batch.Farmer == nil {
		batch.Farmer = &FarmerInput{
			BatchID: batchId,
			Certificates: []string{},
		}
	} else {
		if batch.Farmer.Certificates == nil {
			batch.Farmer.Certificates = []string{}
		}
		if batch.Farmer.FarmingMethod == "" {
			batch.Farmer.FarmingMethod = ""
		}
		if batch.Farmer.PesticideLog == "" {
			batch.Farmer.PesticideLog = ""
		}
		if batch.Farmer.PhotoURL == "" {
			batch.Farmer.PhotoURL = ""
		}
	}
	
	if batch.Distributor == nil {
		batch.Distributor = &DistributorInput{BatchID: batchId}
	}
	if batch.Retailer == nil {
		batch.Retailer = &RetailerInput{BatchID: batchId}
	}
	if batch.Consumer == nil {
		batch.Consumer = &ConsumerInput{BatchID: batchId}
	}
	
	return &batch, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(new(ProduceChaincode))
	if err != nil {
		fmt.Printf("Error create produce chaincode: %s", err)
		return
	}
	if err := chaincode.Start(); err != nil {
		fmt.Printf("Error starting produce chaincode: %s", err)
	}
}
