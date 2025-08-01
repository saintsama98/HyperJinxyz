package consensus

type AssignmentPolicy interface {
	SelectCandidates(task Task, nodes []NodeInfo) []NodeInfo
	AssignTask(task *Task, candidates []NodeInfo) NodeID
}

type DefaultAssignmentPolicy struct{}

func (a *DefaultAssignmentPolicy) SelectCandidates(task Task, nodes []NodeInfo) []NodeInfo {
	// Filter nodes by requirements, reputation, etc.
	var candidates []NodeInfo
	for _, n := range nodes {
		if n.Status == NodeActive && n.Reputation > 0.5 {
			candidates = append(candidates, n)
		}
	}
	return candidates
}

func (a *DefaultAssignmentPolicy) AssignTask(task *Task, candidates []NodeInfo) NodeID {
	// Example: pick the node with the highest reputation
	var best NodeInfo
	for _, n := range candidates {
		if n.Reputation > best.Reputation {
			best = n
		}
	}
	task.AssignedTo = best.ID
	task.Status = TaskAssigned
	return best.ID
}
