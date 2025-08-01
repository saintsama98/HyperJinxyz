package network


import (
	"github.com/saintsama98/framework/internal/crypto"
)

type EncryptedMessage struct {
	ID        string
	Type      string
	Payload   []byte // hopped hash result
	IV        []byte
	SaltChain [][]byte
	Hops      int
	Timestamp int64
}


// this function generates a message with AES encryption + hash hopping
func CreateSecureMessage(id, msgType string, rawPayload []byte, key []byte, hops int64, ts int64) (*EncryptedMessage, error) {
	result, err := crypto.EncryptTransaction(rawPayload, key, int(hops))
	if err != nil {
		return nil, err
	}
	return &EncryptedMessage{
		ID:        id,
		Type:      msgType,
		Payload:   result.FinalPayload,
		IV:        result.IV,
		SaltChain: result.SaltChain,
		Hops:      int(hops),
		Timestamp: ts,
	}, nil
}

type Message struct {
    Type    string `json:"type"`
    Payload string `json:"payload"`
}