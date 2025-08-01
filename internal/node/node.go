package node

import (
	"context"
	"sync"

	"github.com/yourusername/framework/internal/consensus"
	"github.com/yourusername/framework/internal/network"
)

type Node struct {
	ID        consensus.NodeID
	Info      consensus.NodeInfo
	Registry  consensus.NodeRegistry
	Consensus consensus.ConsensusEngine
	Network   network.Network
	mu        sync.RWMutex

	status consensus.NodeStatus

	// Event channel for internal/external events
	Events chan interface{}

	// Context for graceful shutdown
	ctx    context.Context
	cancel context.CancelFunc
}

// NewNode creates a new node with injected dependencies
func NewNode(
	id consensus.NodeID,
	info consensus.NodeInfo,
	registry consensus.NodeRegistry,
	consensusEngine consensus.ConsensusEngine,
	net network.Network,
) *Node {
	ctx, cancel := context.WithCancel(context.Background())
	return &Node{
		ID:        id,
		Info:      info,
		Registry:  registry,
		Consensus: consensusEngine,
		Network:   net,
		Events:    make(chan interface{}, 100),
		ctx:       ctx,
		cancel:    cancel,
		status:    consensus.NodePending,
	}
}

// Start launches all node components
func (n *Node) Start() error {
	n.mu.Lock()
	n.status = consensus.NodeActive
	n.mu.Unlock()
	// Register itself
	if err := n.Registry.RegisterNode(n.Info); err != nil {
		return err
	}
	// Start network
	if err := n.Network.Start(); err != nil {
		return err
	}
	// Optionally: Start consensus monitoring, heartbeat, etc.
	go n.Consensus.MonitorNodes()
	go n.heartbeatLoop()
	return nil
}

// Stop gracefully shuts down the node
func (n *Node) Stop() error {
	n.cancel()
	n.mu.Lock()
	n.status = consensus.NodeStopped
	n.mu.Unlock()
	// Remove itself from registry
	if err := n.Registry.RemoveNode(n.ID); err != nil {
		return err
	}
	// Stop network
	if err := n.Network.Stop(); err != nil {
		return err
	}
	return nil
}

// Status returns the current node status
func (n *Node) Status() consensus.NodeStatus {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.status
}

// heartbeatLoop is a stub for sending heartbeats (to be implemented)
func (n *Node) heartbeatLoop() {
	// TODO: Implement heartbeat sending logic
	<-n.ctx.Done()
}
