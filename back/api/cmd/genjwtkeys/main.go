// Command genjwtkeys prints a new ML-DSA-65 key pair for the access tokens, as the
// JWT_PRIVATE_KEY and JWT_PUBLIC_KEY lines of the .env file.
package main

import (
	"crypto/rand"
	"fmt"
	"log"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"

	"github.com/ismelen/inkomi/back/api/internal/platform/httpauth"
)

func main() {
	var seed [mldsa65.SeedSize]byte
	if _, err := rand.Read(seed[:]); err != nil {
		log.Fatal(err)
	}
	privateKey, publicKey := httpauth.EncodeMLDSAKeys(seed)
	fmt.Printf("JWT_PRIVATE_KEY=%s\nJWT_PUBLIC_KEY=%s\n", privateKey, publicKey)
}
