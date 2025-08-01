package consensus

import (
	"fmt"
	"log"
	"sync"
	"time"

	"framework/internal/blockchain"
)

// Consensus defines the interface for consensus algorithms
type Consensus interface {
	Start() error
	Stop() error
	ValidateBlock(block *blockchain.Block) error
	CreateBlock() (*blockchain.Block, error)
}

// ProofOfStake implements a basic Proof of Stake consensus mechanism
type ProofOfStake struct {
	blockchain *blockchain.Blockchain
	validators map[string]int64 // validator address -> stake amount
	mu         sync.RWMutex
	stopChan   chan struct{}
}

// NewProofOfStake creates a new Proof of Stake consensus instance
func NewProofOfStake(chain *blockchain.Blockchain) *ProofOfStake {
	return &ProofOfStake{
		blockchain: chain,
		validators: make(map[string]int64),
		stopChan:   make(chan struct{}),
	}
}

// Start initializes the consensus mechanism
func (pos *ProofOfStake) Start() error {
	// Start block creation loop
	go pos.blockCreationLoop()
	return nil
}

// Stop gracefully shuts down the consensus mechanism
func (pos *ProofOfStake) Stop() error {
	close(pos.stopChan)
	return nil
}

// ValidateBlock validates a block according to PoS rules
func (pos *ProofOfStake) ValidateBlock(block *blockchain.Block) error {
	pos.mu.RLock()
	defer pos.mu.RUnlock()

	// Check if block creator is a validator
	if _, exists := pos.validators[block.Header.Validator]; !exists {
		return fmt.Errorf("block creator is not a validator")
	}

	// Check if block timestamp is valid
	if block.Header.Timestamp > time.Now().Unix() {
		return fmt.Errorf("block timestamp is in the future")
	}

	// Additional validation can be added here
	return nil
}

// CreateBlock creates a new block using PoS consensus
func (pos *ProofOfStake) CreateBlock() (*blockchain.Block, error) {
	pos.mu.Lock()
	defer pos.mu.Unlock()

	// Select validator based on stake
	validator := pos.selectValidator()
	if validator == "" {
		return nil, fmt.Errorf("no valid validator available")
	}

	// Create new block
	block, err := pos.blockchain.CreateBlock()
	if err != nil {
		return nil, err
	}

	// Set validator
	block.Header.Validator = validator

	return block, nil
}

// AddValidator adds a new validator with their stake
func (pos *ProofOfStake) AddValidator(address string, stake int64) error {
	pos.mu.Lock()
	defer pos.mu.Unlock()

	if stake <= 0 {
		return fmt.Errorf("stake must be positive")
	}

	pos.validators[address] = stake
	return nil
}

// RemoveValidator removes a validator
func (pos *ProofOfStake) RemoveValidator(address string) error {
	pos.mu.Lock()
	defer pos.mu.Unlock()

	delete(pos.validators, address)
	return nil
}

// Helper functions

// blockCreationLoop periodically creates and broadcasts blocks
func (pos *ProofOfStake) blockCreationLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-pos.stopChan:
			return
		case <-ticker.C:
			if err := pos.createAndBroadcastBlock(); err != nil {
				// Log error but continue
				log.Println("[INFO] Error creating block:", err)
			}
		}
	}
}

// createAndBroadcastBlock creates a block and adds it to the blockchain
func (pos *ProofOfStake) createAndBroadcastBlock() error {
	block, err := pos.CreateBlock()
	if err != nil {
		return err
	}

	// In a real implementation, broadcast the block to the network
	// For now, just add it to our blockchain
	return pos.blockchain.AddBlock(block)
}

// selectValidator selects a validator based on their stake
func (pos *ProofOfStake) selectValidator() string {
	// Simple implementation - select validator with highest stake
	var selectedValidator string
	var maxStake int64 = 0

	for validator, stake := range pos.validators {
		if stake > maxStake {
			maxStake = stake
			selectedValidator = validator
		}
	}

	return selectedValidator
}

type DummyConsensus struct{}

func NewDummyConsensus() Consensus {
	return &DummyConsensus{}
}

func (d *DummyConsensus) Start() error {
	return nil
}

func (d *DummyConsensus) Stop() error {
	return nil
}
