package network

import "fmt"

// Client represents a network client
type Client struct{}

// Connect connects to a peer
func (c *Client) Connect(address string) error {
    fmt.Printf("Connecting to peer at %s\n", address)
    return nil
}