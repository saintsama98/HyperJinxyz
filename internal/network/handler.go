package network

import (
    "encoding/json"
    "log"
)

// Handler represents a message handler
type Handler struct{}

// HandleMessage processes incoming messages
func (h *Handler) HandleMessage(msg Message) {
    switch msg.Type {
    case "transaction":
        var tx Transaction
        if err := json.Unmarshal([]byte(msg.Payload), &tx); err != nil {
            log.Printf("Failed to unmarshal transaction: %v", err)
            return
        }
        log.Printf("Processed transaction: %+v", tx)

    case "block":
        var block Block
        if err := json.Unmarshal([]byte(msg.Payload), &block); err != nil {
            log.Printf("Failed to unmarshal block: %v", err)
            return
        }
        log.Printf("Processed block: %+v", block)

    default:
        log.Printf("Unknown message type: %s", msg.Type)
    }
}