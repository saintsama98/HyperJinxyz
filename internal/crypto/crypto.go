package crypto

type TransactionPayload struct {
	FinalPayload []byte
	SaltChain    [][]byte
	IV           []byte
}

func EncryptTransaction(data, key []byte, hopCount int) (*TransactionPayload, error) {
	encrypted, iv, err := EncryptAES256(key, data)
	if err != nil {
		return nil, err
	}

	hopped, salts, err := ApplyHops(encrypted, hopCount)
	if err != nil {
		return nil, err
	}

	return &TransactionPayload{
		FinalPayload: hopped,
		SaltChain:    salts,
		IV:           iv,
	}, nil
}
