package xcrypto_test

import (
	"fmt"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xcrypto"
)

func ExampleGenerateRSAKeys() {
	key, err := xcrypto.GenerateRSAKeys()
	if err != nil {
		fmt.Println("Error:", err)

		return
	}

	fmt.Printf("ID length: %d\n", len(key.ID()))
	fmt.Printf("Has private key: %t\n", key.Private() != nil)
	fmt.Printf("Has public key: %t\n", key.Public() != nil)
	// Output:
	// ID length: 28
	// Has private key: true
	// Has public key: true
}
