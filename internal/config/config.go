package config

// NodeConfig holds the configuration for a node
type NodeConfig struct {
	ID            string
	Port          int
	Peers         []string
	ConsensusType string
	StoragePath   string
}

// DefaultConfig returns a default configuration
func DefaultConfig() *NodeConfig {
	return &NodeConfig{
		Port:          8080,
		ConsensusType: "pos", // Proof of Stake by default
		StoragePath:   "./data",
	}
}

// NetworkConfig holds network-related configuration
type NetworkConfig struct {
	MaxPeers      int
	BootstrapPeers []string
	P2PEnabled    bool
}

// ConsensusConfig holds consensus-related configuration
type ConsensusConfig struct {
	Type           string
	BlockTime      int    // in seconds
	MinValidators  int
	StakeRequired  int64
}

// StorageConfig holds storage-related configuration
type StorageConfig struct {
	Type          string // "leveldb", "badger", etc.
	Path          string
	MaxBlockSize  int64
	Compression   bool
	Encryption    bool
} 