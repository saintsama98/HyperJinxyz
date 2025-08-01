package network

import (
    "testing"
)

func TestTransaction(t *testing.T) {
    tx := Transaction{
        ID:       "tx1",
        Amount:   100,
        Sender:   "Alice",
        Receiver: "Bob",
    }

    if tx.ID != "tx1" {
        t.Errorf("Expected ID 'tx1', got '%s'", tx.ID)
    }
    if tx.Amount != 100 {
        t.Errorf("Expected Amount 100, got %d", tx.Amount)
    }
    if tx.Sender != "Alice" {
        t.Errorf("Expected Sender 'Alice', got '%s'", tx.Sender)
    }
    if tx.Receiver != "Bob" {
        t.Errorf("Expected Receiver 'Bob', got '%s'", tx.Receiver)
    }
}

func TestBlock(t *testing.T) {
    block := Block{
        Index:     1,
        Timestamp: 1620000000,
        Hash:      "abc123",
        PrevHash:  "xyz789",
        Data:      "Block data",
    }

    if block.Index != 1 {
        t.Errorf("Expected Index 1, got %d", block.Index)
    }
    if block.Hash != "abc123" {
        t.Errorf("Expected Hash 'abc123', got '%s'", block.Hash)
    }
    if block.PrevHash != "xyz789" {
        t.Errorf("Expected PrevHash 'xyz789', got '%s'", block.PrevHash)
    }
    if block.Data != "Block data" {
        t.Errorf("Expected Data 'Block data', got '%s'", block.Data)
    }
}