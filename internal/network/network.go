package network

type Network interface {
	Start() error
	Stop() error
}

type DummyNetwork struct{}

func NewDummyNetwork() Network {
	return &DummyNetwork{}
}

func (d *DummyNetwork) Start() error {
	return nil
}

func (d *DummyNetwork) Stop() error {
	return nil
}
