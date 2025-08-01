package encryption

type Encryptor interface {
	Encrypt(data []byte) ([]byte, error)
	Decrypt(data []byte) ([]byte, error)
}

type DummyEncryptor struct{}

func NewDummyEncryptor() Encryptor {
	return &DummyEncryptor{}
}

func (d *DummyEncryptor) Encrypt(data []byte) ([]byte, error) {
	return data, nil
}

func (d *DummyEncryptor) Decrypt(data []byte) ([]byte, error) {
	return data, nil
}
