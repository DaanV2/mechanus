package xrand

import (
	"crypto/rand"
	"encoding/hex"
)

// MustID generates a random hex ID of the specified length and panics if an error occurs.
func MustID(length int) string {
	id, err := ID(length)
	if err != nil {
		panic(err)
	}

	return id
}

// ID generates a random hex ID of the specified length.
func ID(length int) (string, error) {
	l := length / 2
	if length&1 == 1 {
		l++
	}

	data := make([]byte, l)

	_, err := rand.Read(data)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(data)[:length], nil
}
