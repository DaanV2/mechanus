package secrets

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"errors"
	"fmt"
)

// KeySize is the size of the encryption key in bytes, for AES-256.
const KeySize = 32

const keyIDSize = 8

// header starts every encrypted value, its last byte is the version of the format. It starts with a NUL byte,
// which no plain secret does, so values without it are plain.
var header = []byte("\x00mse\x01")

var (
	// ErrKeyMissing is returned when a secret is encrypted and there is no key.
	ErrKeyMissing = errors.New("the key of the encrypted secrets is missing")
	// ErrWrongKey is returned when a secret was encrypted with another key.
	ErrWrongKey = errors.New("the secrets were encrypted with another key")
	// ErrCorrupted is returned when an encrypted value was changed, or belongs to another entry.
	ErrCorrupted = errors.New("the encrypted value was changed or belongs to another entry")
)

// Box seals secrets before they are stored and opens them again. The stored form is the header, the ID of the
// key, the nonce and the AES-GCM ciphertext, with the name of the entry as additional data.
type Box struct {
	aead    cipher.AEAD // nil without a key
	keyID   []byte
	encrypt bool
}

// NewBox creates a box. The key may only be nil when encrypt is false.
func NewBox(key []byte, encrypt bool) (*Box, error) {
	if key == nil && !encrypt {
		return &Box{}, nil
	}
	if len(key) != KeySize {
		return nil, ErrInvalidKey
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("creating the cipher: %w", err)
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("creating the cipher: %w", err)
	}

	sum := sha256.Sum256(key)

	return &Box{aead: aead, keyID: sum[:keyIDSize], encrypt: encrypt}, nil
}

// IsEncrypted reports whether a stored value is encrypted.
func IsEncrypted(stored []byte) bool {
	return bytes.HasPrefix(stored, header)
}

// Encrypts reports whether the box encrypts what it seals.
func (b *Box) Encrypts() bool {
	return b.encrypt
}

// Seal returns the form in which the value of the named entry is stored.
func (b *Box) Seal(name string, value []byte) ([]byte, error) {
	if !b.encrypt {
		return value, nil
	}

	result := append(append([]byte{}, header...), b.keyID...)

	// The nonce has to be nil: the AEAD of NewGCMWithRandomNonce generates one itself
	return b.aead.Seal(result, nil, value, []byte(name)), nil //nolint:gosec // G407, not a fixed nonce
}

// Open returns the value of the named entry from its stored form, plain values are returned as they are.
func (b *Box) Open(name string, stored []byte) ([]byte, error) {
	if !IsEncrypted(stored) {
		return stored, nil
	}
	if b.aead == nil {
		return nil, ErrKeyMissing
	}

	rest := stored[len(header):]
	if len(rest) < keyIDSize {
		return nil, ErrCorrupted
	}
	if !bytes.Equal(rest[:keyIDSize], b.keyID) {
		return nil, ErrWrongKey
	}

	value, err := b.aead.Open(nil, nil, rest[keyIDSize:], []byte(name))
	if err != nil {
		return nil, ErrCorrupted
	}

	return value, nil
}
