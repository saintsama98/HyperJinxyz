package consensus

type ReputationSystem interface {
	Adjust(nodeID NodeID, delta float64)
	Get(nodeID NodeID) float64
}

type SimpleReputation struct {
	scores map[NodeID]float64
}

func NewSimpleReputation() *SimpleReputation {
	return &SimpleReputation{scores: make(map[NodeID]float64)}
}
func (r *SimpleReputation) Adjust(nodeID NodeID, delta float64) {
	r.scores[nodeID] += delta
}
func (r *SimpleReputation) Get(nodeID NodeID) float64 {
	return r.scores[nodeID]
}
