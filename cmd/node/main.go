package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourusername/framework/internal/consensus"
	"github.com/yourusername/framework/internal/network"
	"github.com/yourusername/framework/internal/node"
)

func main() {
	// Parse command line flags
	nodeID := flag.String("id", "", "Node ID")
	port := flag.Int("port", 8080, "Port to listen on")
	flag.Parse()

	if *nodeID == "" {
		log.Fatal("Node ID is required")
	}

	// Create in-memory registries
	nodeRegistry := consensus.NewInMemoryNodeRegistry()
	taskRegistry := consensus.NewInMemoryTaskRegistry()

	// Create consensus engine (using your modular setup)
	acceptance := &consensus.DefaultAcceptancePolicy{}
	monitor := &consensus.DefaultMonitor{
		registry:   nodeRegistry,
		reputation: consensus.NewSimpleReputation(),
	}
	assigner := &consensus.DefaultAssignmentPolicy{}
	consensusEngine := consensus.NewModularConsensus(nodeRegistry, monitor, assigner, acceptance)

	// Create network (use your real or dummy implementation)
	net := network.NewDummyNetwork()

	// Node info
	nodeInfo := consensus.NodeInfo{
		ID:           *nodeID,
		PublicKey:    "pubkey-1",
		Capabilities: map[string]interface{}{"storage": true},
		Compliance:   []string{"GDPR"},
		Reputation:   1.0,
		Status:       consensus.NodePending,
	}

	// Create and start node
	n := node.NewNode(*nodeID, nodeInfo, nodeRegistry, consensusEngine, net)
	if err := n.Start(); err != nil {
		log.Fatalf("Failed to start node: %v", err)
	}

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	// Graceful shutdown
	if err := n.Stop(); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}
}
