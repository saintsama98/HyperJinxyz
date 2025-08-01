package consensus

import "fmt"

// Raft implements a Raft-based consensus mechanism
type Raft struct {
	Nodes       []string            // List of all nodes in the network
	PactGroups  map[string][]string // Map of group IDs to node lists
	Leader      string              // Current leader node
	GroupLeader map[string]string   // Map of group IDs to their leaders
}

func (r *Raft) CreatePactGroups(groupSize int) {
	r.PactGroups = make(map[string][]string)
	groupID := 1

	for i := 0; i < len(r.Nodes); i += groupSize {
		end := i + groupSize
		if end > len(r.Nodes) {
			end = len(r.Nodes)
		}
		group := r.Nodes[i:end]
		r.PactGroups[fmt.Sprintf("Group%d", groupID)] = group
		groupID++
	}

	fmt.Println("Pact Groups created:", r.PactGroups)
}

// Start starts the Raft consensus mechanism
func (r *Raft) Start() error {
	fmt.Println("Raft consensus started")
	return nil
}

// Stop stops the Raft consensus mechanism
func (r *Raft) Stop() error {
	fmt.Println("Raft consensus stopped")
	return nil
}

func (r *Raft) AssignGroupLeaders() {
	r.GroupLeader = make(map[string]string)

	for groupID, nodes := range r.PactGroups {
		if len(nodes) > 0 {
			r.GroupLeader[groupID] = nodes[0] // Assign the first node as the leader
		}
	}

	fmt.Println("Group Leaders assigned:", r.GroupLeader)
}

func (r *Raft) StartGroupConsensus(groupID string) error {
	leader, exists := r.GroupLeader[groupID]
	if !exists {
		return fmt.Errorf("Group %s does not exist", groupID)
	}

	fmt.Printf("Starting consensus for Group %s with leader %s\n", groupID, leader)
	// Simulate consensus logic here
	return nil
}

func (r *Raft) StartGlobalConsensus() error {
	fmt.Println("Starting global consensus...")
	for groupID := range r.PactGroups {
		err := r.StartGroupConsensus(groupID)
		if err != nil {
			return fmt.Errorf("Failed consensus for Group %s: %v", groupID, err)
		}
	}
	fmt.Println("Global consensus completed successfully")
	return nil
}
