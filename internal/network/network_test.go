package network

import (
    "testing"
    "time"
)

func TestClientConnect(t *testing.T) {
    client := &Client{}

    // Create a secure message
    rawPayload := []byte("Test payload")
    key := []byte("thisisaverysecurekey123456789012") // 32 bytes for AES-256
    hops := int64(3)
    timestamp := time.Now().Unix()op+

    message, err := CreateSecureMessage("test-id", "test-type", rawPayload, key, hops, timestamp)
    if err != nil {
        t.Fatalf("failed to create secure message: %v", err)
    }

    // Simulate sending the message
    err = client.Connect("localhost:8080")
    if err != nil {
        t.Errorf("failed to connect to peer: %v", err)
    }

    // Log the message for debugging
    t.Logf("Encrypted message: %+v", message)
}

// TestServerStart tests the Server's ability to start
func TestServerStart(t *testing.T) {
    handler := &Handler{}
    server := NewServer(":8080", handler)

    go func() {
        err := server.Start()
        if err != nil {
            t.Errorf("failed to start server: %v", err)
        }
    }()
}