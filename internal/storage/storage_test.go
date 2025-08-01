package storage

import (
    "os"
    "testing"

    "github.com/yourusername/framework/internal/blockchain"
)

// TestFileStorage tests the FileStorage implementation
func TestFileStorage(t *testing.T) {
    tempDir := "test_storage"
    defer os.RemoveAll(tempDir)

    fs, err := NewStorage("node1")
    if err != nil {
        t.Fatalf("failed to initialize FileStorage: %v", err)
    }

    block := &blockchain.Block{
        Header: blockchain.BlockHeader{
            Version:      1,
            PreviousHash: "abc123",
            Timestamp:    1681234567,
            Height:       1,
            MerkleRoot:   "merkle123",
            Validator:    "validator1",
        },
    }

    err = fs.StoreBlock(block)
    if err != nil {
        t.Fatalf("failed to store block: %v", err)
    }

    retrievedBlock, err := fs.GetBlockByHeight(1)
    if err != nil {
        t.Fatalf("failed to retrieve block by height: %v", err)
    }

    if retrievedBlock.Header.Height != block.Header.Height {
        t.Errorf("expected block height %d, got %d", block.Header.Height, retrievedBlock.Header.Height)
    }
}