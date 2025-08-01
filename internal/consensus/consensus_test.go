package consensus

import (
    "testing"

    "github.com/yourusername/framework/internal/blockchain"
)

// TestProofOfStake tests the Proof of Stake consensus mechanism
func TestProofOfStake(t *testing.T) {
    bc := blockchain.NewBlockchain()
    pos := NewProofOfStake(bc)

    // Add validators
    err := pos.AddValidator("validator1", 100)
    if err != nil {
        t.Errorf("failed to add validator: %v", err)
    }

    err = pos.AddValidator("validator2", 200)
    if err != nil {
        t.Errorf("failed to add validator: %v", err)
    }

    // Start consensus
    err = pos.Start()
    if err != nil {
        t.Errorf("failed to start consensus: %v", err)
    }

    // Stop consensus
    err = pos.Stop()
    if err != nil {
        t.Errorf("failed to stop consensus: %v", err)
    }
}