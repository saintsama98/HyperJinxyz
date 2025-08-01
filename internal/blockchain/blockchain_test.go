package blockchain

import (
    "testing"
    "time"
)

// TestNewBlockchain tests the creation of a new blockchain
func TestNewBlockchain(t *testing.T) {
    bc := NewBlockchain()

    if len(bc.blocks) != 1 {
        t.Errorf("expected blockchain to have 1 block, got %d", len(bc.blocks))
    }

    genesisBlock := bc.blocks[0]
    if genesisBlock.Header.Height != 0 {
        t.Errorf("expected genesis block height to be 0, got %d", genesisBlock.Header.Height)
    }
}

// TestAddPendingTransaction tests adding a transaction to the pending pool
func TestAddPendingTransaction(t *testing.T) {
    bc := NewBlockchain()

    tx := &Transaction{
        ID:        "tx1",
        Type:      "transfer",
        Data:      "Alice pays Bob 10 tokens",
        Timestamp: time.Now().Unix(),
        Signer:    "Alice",
        Signature: "signature",
    }

    err := bc.AddPendingTransaction(tx)
    if err != nil {
        t.Errorf("failed to add transaction: %v", err)
    }

    if len(bc.pendingTxs) != 1 {
        t.Errorf("expected 1 pending transaction, got %d", len(bc.pendingTxs))
    }
}

// TestCreateBlock tests creating a block from pending transactions
func TestCreateBlock(t *testing.T) {
    bc := NewBlockchain()

    tx := &Transaction{
        ID:        "tx1",
        Type:      "transfer",
        Data:      "Alice pays Bob 10 tokens",
        Timestamp: time.Now().Unix(),
        Signer:    "Alice",
        Signature: "signature",
    }

    _ = bc.AddPendingTransaction(tx)

    block, err := bc.CreateBlock()
    if err != nil {
        t.Errorf("failed to create block: %v", err)
    }

    if len(block.Transactions) != 1 {
        t.Errorf("expected block to have 1 transaction, got %d", len(block.Transactions))
    }

    if block.Header.Height != 1 {
        t.Errorf("expected block height to be 1, got %d", block.Header.Height)
    }
}

// TestValidateBlock tests block validation
func TestValidateBlock(t *testing.T) {
    bc := NewBlockchain()

    tx := &Transaction{
        ID:        "tx1",
        Type:      "transfer",
        Data:      "Alice pays Bob 10 tokens",
        Timestamp: time.Now().Unix(),
        Signer:    "Alice",
        Signature: "signature",
    }

    _ = bc.AddPendingTransaction(tx)

    block, _ := bc.CreateBlock()

    err := validateBlock(block, bc.blocks[0])
    if err != nil {
        t.Errorf("block validation failed: %v", err)
    }
}