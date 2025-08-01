package blockchain

import "fmt"

// ValidateBlock checks if a block is valid
func ValidateBlock(block *Block, previousBlock *Block) error {
    // Check if the previous hash matches
    if block.Header.PreviousHash != calculateBlockHash(previousBlock) {
        return fmt.Errorf("invalid previous hash")
    }

    // Check if the block height is correct
    if block.Header.Height != previousBlock.Header.Height+1 {
        return fmt.Errorf("invalid block height")
    }

    // Additional validation logic can be added here
    return nil
}

// ValidateTransaction checks if a transaction is valid
func ValidateTransaction(tx *Transaction) error {
    if tx.ID == "" || tx.Data == "" || tx.Signer == "" {
        return fmt.Errorf("transaction is missing required fields")
    }

    // Additional validation logic can be added here
    return nil
}