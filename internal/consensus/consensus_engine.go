package consensus

import "errors"

var (
	ErrNoCandidates = errors.New("no suitable candidates for task assignment")
)

type ConsensusEngine interface {
	AcceptNode(node NodeInfo) error
	MonitorNodes()
	AssignWork(task Task) (NodeID, error)
	ReportTaskProgress(nodeID NodeID, taskID TaskID, progress float64)
	FinalizeTask(taskID TaskID, success bool)
}

type ModularConsensus struct {
	registry   NodeRegistry
	monitor    Monitor
	assigner   AssignmentPolicy
	acceptance AcceptancePolicy
}

func NewModularConsensus(reg NodeRegistry, mon Monitor, assign AssignmentPolicy, accept AcceptancePolicy) *ModularConsensus {
	return &ModularConsensus{
		registry:   reg,
		monitor:    mon,
		assigner:   assign,
		acceptance: accept,
	}
}

func (c *ModularConsensus) AcceptNode(node NodeInfo) error {
	if err := c.acceptance.ValidateJoinRequest(node); err != nil {
		return err
	}
	if err := c.acceptance.ChallengeNode(node); err != nil {
		return err
	}
	approved, err := c.acceptance.ConsensusApprove(node)
	if err != nil || !approved {
		return err
	}
	return c.registry.RegisterNode(node)
}

func (c *ModularConsensus) MonitorNodes() {
	// Periodically check heartbeats, audit nodes, update reputation, etc.
}

func (c *ModularConsensus) AssignWork(task Task) (NodeID, error) {
	nodes := c.registry.ListNodes()
	candidates := c.assigner.SelectCandidates(task, nodes)
	if len(candidates) == 0 {
		return "", ErrNoCandidates
	}
	assigned := c.assigner.AssignTask(&task, candidates)
	return assigned, nil
}

func (c *ModularConsensus) ReportTaskProgress(nodeID NodeID, taskID TaskID, progress float64) {
	// Update progress, handle failures, reassign if needed
}

func (c *ModularConsensus) FinalizeTask(taskID TaskID, success bool) {
	// Mark task as complete/failed, update reputation, distribute rewards/penalties
}
