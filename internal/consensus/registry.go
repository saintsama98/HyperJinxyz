package consensus

import (
	"errors"
	"sync"
)

var (
	ErrNodeNotFound = errors.New("node not found")
	ErrTaskNotFound = errors.New("task not found")
)

// InMemoryNodeRegistry implements NodeRegistry interface
type InMemoryNodeRegistry struct {
	mu    sync.RWMutex
	nodes map[NodeID]NodeInfo
}

func NewInMemoryNodeRegistry() *InMemoryNodeRegistry {
	return &InMemoryNodeRegistry{
		nodes: make(map[NodeID]NodeInfo),
	}
}

func (r *InMemoryNodeRegistry) RegisterNode(node NodeInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nodes[node.ID] = node
	return nil
}

func (r *InMemoryNodeRegistry) ApproveNode(nodeID NodeID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.nodes[nodeID]
	if !ok {
		return ErrNodeNotFound
	}
	node.Status = NodeActive
	r.nodes[nodeID] = node
	return nil
}

func (r *InMemoryNodeRegistry) RejectNode(nodeID NodeID, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.nodes[nodeID]
	if !ok {
		return ErrNodeNotFound
	}
	node.Status = NodeBanned
	r.nodes[nodeID] = node
	return nil
}

func (r *InMemoryNodeRegistry) RemoveNode(nodeID NodeID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.nodes, nodeID)
	return nil
}

func (r *InMemoryNodeRegistry) GetNode(nodeID NodeID) (NodeInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	node, ok := r.nodes[nodeID]
	if !ok {
		return NodeInfo{}, ErrNodeNotFound
	}
	return node, nil
}

func (r *InMemoryNodeRegistry) ListNodes() []NodeInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	nodes := make([]NodeInfo, 0, len(r.nodes))
	for _, n := range r.nodes {
		nodes = append(nodes, n)
	}
	return nodes
}

// Optional: In-memory task registry for tracking tasks
type InMemoryTaskRegistry struct {
	mu    sync.RWMutex
	tasks map[TaskID]Task
}

func NewInMemoryTaskRegistry() *InMemoryTaskRegistry {
	return &InMemoryTaskRegistry{
		tasks: make(map[TaskID]Task),
	}
}

func (r *InMemoryTaskRegistry) RegisterTask(task Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRegistry) GetTask(taskID TaskID) (Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.tasks[taskID]
	if !ok {
		return Task{}, ErrTaskNotFound
	}
	return task, nil
}

func (r *InMemoryTaskRegistry) ListTasks() []Task {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tasks := make([]Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		tasks = append(tasks, t)
	}
	return tasks
}

func (r *InMemoryTaskRegistry) RemoveTask(taskID TaskID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tasks, taskID)
	return nil
}
