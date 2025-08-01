package crypto

import (
	"crypto/rand"
	"crypto/sha256"
)

func ApplyHops(data []byte, hopCount int) ([]byte, [][]byte, error) {
	var salts [][]byte
	for i := 0; i < hopCount; i++ {
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return nil, nil, err
		}
		combined := append(salt, data...)
		hashed := sha256.Sum256(combined)
		data = hashed[:]
		salts = append(salts, salt)
	}
	return data, salts, nil
}
