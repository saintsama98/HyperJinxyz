package network

// Transaction represents a blockchain transaction
type Transaction struct {
    ID     string `json:"id"`
    Amount int64  `json:"amount"`
    Sender string `json:"sender"`
    Receiver string `json:"receiver"`
}

// Block represents a blockchain block
type Block struct {
    Index     int    `json:"index"`
    Timestamp int64  `json:"timestamp"`
    Hash      string `json:"hash"`
    PrevHash  string `json:"prev_hash"`
    Data      string `json:"data"`
}