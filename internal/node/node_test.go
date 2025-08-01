package node

import (
    "testing"

    "github.com/yourusername/framework/internal/config"
)

// TestNodeLifecycle tests the lifecycle of a node
func TestNodeLifecycle(t *testing.T) {
    cfg := &config.NodeConfig{
        ID:   "node1",
        Port: 8080,
    }

    node := NewNode(cfg)

    // Start the node
    err := node.Start()
    if err != nil {
        t.Errorf("failed to start node: %v", err)
    }

    // Stop the node
    err = node.Stop()
    if err != nil {
        t.Errorf("failed to stop node: %v", err)
    }
}