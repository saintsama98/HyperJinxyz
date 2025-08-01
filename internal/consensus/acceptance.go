package consensus

type NodeRegistry interface {
	RegisterNode(node NodeInfo) error
	ApproveNode(nodeID NodeID) error
	RejectNode(nodeID NodeID, reason string) error
	RemoveNode(nodeID NodeID) error
	GetNode(nodeID NodeID) (NodeInfo, error)
	ListNodes() []NodeInfo
}

type AcceptancePolicy interface {
	ValidateJoinRequest(node NodeInfo) error
	ChallengeNode(node NodeInfo) error
	ConsensusApprove(node NodeInfo) (bool, error)
}

type DefaultAcceptancePolicy struct{}

func (p *DefaultAcceptancePolicy) ValidateJoinRequest(node NodeInfo) error {
	// Check signature, compliance, minimum stake, etc.
	return nil
}
func (p *DefaultAcceptancePolicy) ChallengeNode(node NodeInfo) error {
	// Optionally issue a challenge (e.g., proof-of-resource)
	return nil
}
func (p *DefaultAcceptancePolicy) ConsensusApprove(node NodeInfo) (bool, error) {
	// Simulate consensus approval (replace with real consensus logic)
	return true, nil
}
