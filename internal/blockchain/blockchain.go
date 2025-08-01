package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Block represents a block in the blockchain
type Block struct {
	Header       BlockHeader
	Transactions []*Transaction
	Signature    string
}

// BlockHeader contains the metadata of a block
type BlockHeader struct {
	Version      int64
	PreviousHash string
	Timestamp    int64
	MerkleRoot   string
	Height       int64
	Validator    string
}

// Transaction represents a single transaction in the blockchain
type Transaction struct {
	ID        string
	Type      string
	Data      string
	Timestamp int64
	Signer    string
	Signature string
}

// Blockchain represents the main blockchain structure
type Blockchain struct {
	blocks        []*Block
	pendingTxs    []*Transaction
	currentHeight int64
	lastBlockHash string
}

// NewBlockchain creates a new blockchain instance
func NewBlockchain() *Blockchain {
	genesisBlock := &Block{
		Header: BlockHeader{
			Version:      1,
			PreviousHash: "",
			Timestamp:    time.Now().Unix(),
			Height:       0,
		},
	}
	return &Blockchain{
		blocks:        []*Block{genesisBlock},
		currentHeight: 0,
		lastBlockHash: calculateBlockHash(genesisBlock),
	}
}

// AddPendingTransaction adds a new transaction to the pending pool
func (bc *Blockchain) AddPendingTransaction(tx *Transaction) error {
	if err := tx.Validate(); err != nil {
		return fmt.Errorf("invalid transaction: %v", err)
	}
	bc.pendingTxs = append(bc.pendingTxs, tx)
	return nil
}

// CreateBlock creates a new block from pending transactions
func (bc *Blockchain) CreateBlock() (*Block, error) {
	if len(bc.pendingTxs) == 0 {
		return nil, fmt.Errorf("no pending transactions")
	}

	block := &Block{
		Header: BlockHeader{
			Version:      1,
			PreviousHash: bc.lastBlockHash,
			Timestamp:    time.Now().Unix(),
			Height:       bc.currentHeight + 1,
		},
		Transactions: bc.pendingTxs,
	}

	// Calculate Merkle root
	merkleRoot, err := calculateMerkleRoot(block.Transactions)
	if err != nil {
		return nil, err
	}
	block.Header.MerkleRoot = merkleRoot

	// Clear pending transactions
	bc.pendingTxs = make([]*Transaction, 0)

	return block, nil
}

// AddBlock adds a new block to the blockchain
func (bc *Blockchain) AddBlock(block *Block) error {
	if err := validateBlock(block, bc.blocks[len(bc.blocks)-1]); err != nil {
		return fmt.Errorf("block validation failed: %v", err)
	}

	bc.blocks = append(bc.blocks, block)
	bc.currentHeight = block.Header.Height
	bc.lastBlockHash = calculateBlockHash(block)
	return nil
}

// Helper functions

// Validate checks if a transaction is valid
func (tx *Transaction) Validate() error {
	if tx.ID == "" || tx.Data == "" || tx.Signer == "" {
		return fmt.Errorf("missing required fields")
	}
	return nil
}

// calculateBlockHash calculates the hash of a block
func calculateBlockHash(block *Block) string {
	data, _ := json.Marshal(block.Header)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// calculateMerkleRoot calculates the Merkle root of a list of transactions
func calculateMerkleRoot(txs []*Transaction) (string, error) {
	if len(txs) == 0 {
		return "", fmt.Errorf("no transactions to calculate Merkle root")
	}

	var hashes []string
	for _, tx := range txs {
		hash := sha256.Sum256([]byte(tx.ID))
		hashes = append(hashes, hex.EncodeToString(hash[:]))
	}

	for len(hashes) > 1 {
		var newLevel []string
		for i := 0; i < len(hashes); i += 2 {
			if i+1 < len(hashes) {
				combined := hashes[i] + hashes[i+1]
				hash := sha256.Sum256([]byte(combined))
				newLevel = append(newLevel, hex.EncodeToString(hash[:]))
			} else {
				newLevel = append(newLevel, hashes[i])
			}
		}
		hashes = newLevel
	}

	return hashes[0], nil
}

// validateBlock validates a block against the previous block
func validateBlock(block, prevBlock *Block) error {
	if block.Header.PreviousHash != calculateBlockHash(prevBlock) {
		return fmt.Errorf("invalid previous hash")
	}
	if block.Header.Height != prevBlock.Header.Height+1 {
		return fmt.Errorf("invalid block height")
	}
	return nil
}