package state

// State represents the world state
type State struct {
    data map[string]string
}

// NewState initializes a new state
func NewState() *State {
    return &State{data: make(map[string]string)}
}

// Get retrieves a value from the state
func (s *State) Get(key string) string {
    return s.data[key]
}

// Put updates the state
func (s *State) Put(key, value string) {
    s.data[key] = value
}