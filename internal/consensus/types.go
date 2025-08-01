package consensus

type NodeID string
type TaskID string

type NodeInfo struct {
	ID           NodeID
	PublicKey    string
	Capabilities map[string]interface{}
	Compliance   []string
	Reputation   float64
	Status       NodeStatus
}

type NodeStatus string

const (
	NodePending  NodeStatus = "pending"
	NodeActive   NodeStatus = "active"
	NodeInactive NodeStatus = "inactive"
	NodeBanned   NodeStatus = "banned"
)

type Task struct {
	ID           TaskID
	Type         string
	Requirements map[string]interface{}
	Deadline     int64
	Reward       float64
	AssignedTo   NodeID
	Status       TaskStatus
}

type TaskStatus string

const (
	TaskOpen      TaskStatus = "open"
	TaskAssigned  TaskStatus = "assigned"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
	TaskFailed    TaskStatus = "failed"
)

type Heartbeat struct {
	NodeID    NodeID
	Timestamp int64
	Workload  float64
	Resources map[string]interface{}
	Signature string
}
