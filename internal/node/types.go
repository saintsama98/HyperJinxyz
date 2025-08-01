package node

// NodeStatus represents the current status of the node
type NodeStatus string

const (
	NodeStarting NodeStatus = "starting"
	NodeRunning  NodeStatus = "running"
	NodeStopped  NodeStatus = "stopped"
	NodeError    NodeStatus = "error"
)

// NodeEvent represents an event in the node's lifecycle
type NodeEvent struct {
	Type    string
	Message string
	Data    interface{}
}
