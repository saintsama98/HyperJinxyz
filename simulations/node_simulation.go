package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/saintsama98/framework/internal/network"
)

// Node represents a blockchain node
type Node struct {
	ID           string
	Key          []byte
	Hops         int
	Transactions []network.Transaction
	Blocks       []network.Block
}

func (n *Node) StoreTransaction(tx network.Transaction) {
	n.Transactions = append(n.Transactions, tx)
}

func (n *Node) StoreBlock(block network.Block) {
	n.Blocks = append(n.Blocks, block)
}

func (n *Node) CreateBlock() network.Block {
	block := network.Block{
		Index:     len(n.Blocks) + 1,
		Timestamp: time.Now().Unix(),
		Hash:      fmt.Sprintf("randomhash%d", rand.Int()),
		PrevHash:  "previoushash",
		Data:      fmt.Sprintf("Block containing %d transactions", len(n.Transactions)),
	}
	n.StoreBlock(block)
	n.Transactions = []network.Transaction{} // Clear transactions after creating a block
	return block
}

func (n *Node) SendTransaction(receiver *Node, tx network.Transaction) {
	// Simulate creating a secure message
	rawPayload := []byte(fmt.Sprintf("Transaction: %+v", tx))
	timestamp := time.Now().Unix()

	message, err := network.CreateSecureMessage(n.ID, "transaction", rawPayload, n.Key, int64(n.Hops), timestamp)
	if err != nil {
		fmt.Printf("Node %s failed to send transaction: %v\n", n.ID, err)
		return
	}

	// Log the encrypted payload and metadata
	fmt.Printf("Node %s encrypted transaction for Node %s:\n", n.ID, receiver.ID)
	fmt.Printf("Encrypted Payload: %x\n", message.Payload) // Display encrypted payload in hex format
	fmt.Printf("IV: %x\n", message.IV)                     // Display initialization vector
	fmt.Printf("Salt Chain: %x\n", message.SaltChain)      // Display salts used for hopping
	fmt.Printf("Hops: %d\n", message.Hops)
	fmt.Printf("Timestamp: %d\n", message.Timestamp)

	// Store the transaction
	n.StoreTransaction(tx)

	// Simulate sending the message
	fmt.Printf("Node %s sent a transaction to Node %s: %+v\n", n.ID, receiver.ID, message)
}

func main() {
	// Create nodes
	nodeA := &Node{ID: "NodeA", Key: []byte("thisisaverysecurekey123456789012"), Hops: 3}
	nodeB := &Node{ID: "NodeB", Key: []byte("thisisaverysecurekey123456789012"), Hops: 2}

	// Simulate transaction data
	tx := network.Transaction{
		ID:       fmt.Sprintf("tx%d", rand.Intn(1000)),
		Amount:   rand.Int63n(1000), // Random amount
		Sender:   "AnonymousSender",
		Receiver: "AnonymousReceiver",
	}
	fmt.Printf("Simulated Transaction: %+v\n", tx)

	// Send the transaction
	nodeA.SendTransaction(nodeB, tx)

	// Create a block after transactions
	block := nodeA.CreateBlock()
	fmt.Printf("NodeA created a block: %+v\n", block)
}
