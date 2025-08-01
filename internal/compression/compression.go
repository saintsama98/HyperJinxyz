package compression

type Compressor interface {
	Compress(data []byte) ([]byte, error)
	Decompress(data []byte) ([]byte, error)
}

type DummyCompressor struct{}

func NewDummyCompressor() Compressor {
	return &DummyCompressor{}
}

func (d *DummyCompressor) Compress(data []byte) ([]byte, error) {
	return data, nil
}

func (d *DummyCompressor) Decompress(data []byte) ([]byte, error) {
	return data, nil
}
