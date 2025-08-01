package crypto

import (
    "bytes"
    "testing"
)

func TestEncryptAES256(t *testing.T) {
    key := []byte("thisisaverysecurekey123456789012") // 32 bytes for AES-256
    plaintext := []byte("Test encryption payload")

    // Encrypt the plaintext
    ciphertext, iv, err := EncryptAES256(key, plaintext)
    if err != nil {
        t.Fatalf("Encryption failed: %v", err)
    }

    // Decrypt the ciphertext
    decrypted, err := DecryptAES256(key, iv, ciphertext)
    if err != nil {
        t.Fatalf("Decryption failed: %v", err)
    }

    // Verify the decrypted text matches the original plaintext
    if !bytes.Equal(decrypted, plaintext) {
        t.Errorf("Decrypted text does not match plaintext. Got: %s, Want: %s", decrypted, plaintext)
    }
}

func TestApplyHops(t *testing.T) {
    data := []byte("Test hopping payload")
    hopCount := 3

    // Apply hops
    hoppedData, salts, err := ApplyHops(data, hopCount)
    if err != nil {
        t.Fatalf("Hopping failed: %v", err)
    }

    // Verify the number of salts matches the hop count
    if len(salts) != hopCount {
        t.Errorf("Expected %d salts, got %d", hopCount, len(salts))
    }

    // Verify the hopped data is not equal to the original data
    if bytes.Equal(hoppedData, data) {
        t.Error("Hopped data should not match the original data")
    }
}