package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yourusername/framework/internal/blockchain"
)

// Storage interface defines the methods that any storage implementation must satisfy
type Storage interface {
	StoreBlock(block *blockchain.Block) error
	GetBlockByHeight(height int64) (*blockchain.Block, error)
	GetBlockByHash(hash string) (*blockchain.Block, error)
	GetLatestBlock() (*blockchain.Block, error)
	Close() error
}

// FileStorage implements the Storage interface using the filesystem
type FileStorage struct {
	basePath string
	mu       sync.RWMutex
}

// NewStorage creates a new storage instance
func NewStorage(nodeID string) (Storage, error) {
	basePath := filepath.Join("data", nodeID)
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %v", err)
	}

	return &FileStorage{
		basePath: basePath,
	}, nil
}

// StoreBlock saves a block to the filesystem
func (s *FileStorage) StoreBlock(block *blockchain.Block) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Serialize block
	data, err := json.Marshal(block)
	if err != nil {
		return fmt.Errorf("failed to marshal block: %v", err)
	}

	// Save block to file
	filename := filepath.Join(s.basePath, fmt.Sprintf("block_%d.json", block.Header.Height))
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write block file: %v", err)
	}

	return nil
}

// GetBlockByHeight retrieves a block by its height
func (s *FileStorage) GetBlockByHeight(height int64) (*blockchain.Block, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := filepath.Join(s.basePath, "blocks", fmt.Sprintf("block_%d.json", height))
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("block not found")
		}
		return nil, fmt.Errorf("failed to read block file: %v", err)
	}

	var block blockchain.Block
	if err := json.Unmarshal(data, &block); err != nil {
		return nil, fmt.Errorf("failed to unmarshal block: %v", err)
	}

	return &block, nil
}

// GetBlockByHash retrieves a block by its hash
func (s *FileStorage) GetBlockByHash(hash string) (*blockchain.Block, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// In a real implementation, we would maintain an index of block hashes
	// For now, we'll iterate through blocks to find the matching hash
	blockDir := filepath.Join(s.basePath, "blocks")
	files, err := os.ReadDir(blockDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read blocks directory: %v", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		data, err := os.ReadFile(filepath.Join(blockDir, file.Name()))
		if err != nil {
			continue
		}

		var block blockchain.Block
		if err := json.Unmarshal(data, &block); err != nil {
			continue
		}

		// Calculate block hash and compare
		blockHash := calculateBlockHash(&block)
		if blockHash == hash {
			return &block, nil
		}
	}

	return nil, fmt.Errorf("block not found")
}

// GetLatestBlock retrieves the most recent block
func (s *FileStorage) GetLatestBlock() (*blockchain.Block, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	blockDir := filepath.Join(s.basePath, "blocks")
	files, err := os.ReadDir(blockDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read blocks directory: %v", err)
	}

	var latestBlock *blockchain.Block
	var latestHeight int64 = -1

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		data, err := os.ReadFile(filepath.Join(blockDir, file.Name()))
		if err != nil {
			continue
		}

		var block blockchain.Block
		if err := json.Unmarshal(data, &block); err != nil {
			continue
		}

		if block.Header.Height > latestHeight {
			latestHeight = block.Header.Height
			latestBlock = &block
		}
	}

	if latestBlock == nil {
		return nil, fmt.Errorf("no blocks found")
	}

	return latestBlock, nil
}

// Close closes the storage
func (s *FileStorage) Close() error {
	// Nothing to do for file storage
	return nil
}

// Helper function to calculate block hash
func calculateBlockHash(block *blockchain.Block) string {
	// This should match the hash calculation in the blockchain package
	data, _ := json.Marshal(block.Header)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

type DummyStorage struct{}

func NewDummyStorage() Storage {
	return &DummyStorage{}
}

func (d *DummyStorage) Close() error {
	return nil
}
