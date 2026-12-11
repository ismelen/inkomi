package httpauth

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// ParseMLDSAPrivateKey reads a private key from the base64 of its 32 byte seed.
func ParseMLDSAPrivateKey(seedBase64 string) (*mldsa65.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(seedBase64))
	if err != nil {
		return nil, fmt.Errorf("decode ml-dsa-65 seed: %w", err)
	}
	if len(raw) != mldsa65.SeedSize {
		return nil, fmt.Errorf("ml-dsa-65 seed must have %d bytes, got %d", mldsa65.SeedSize, len(raw))
	}
	var seed [mldsa65.SeedSize]byte
	copy(seed[:], raw)
	_, privateKey := mldsa65.NewKeyFromSeed(&seed)
	return privateKey, nil
}

// DeriveMLDSAPublicKey derives the public key of the private key whose seed ParseMLDSAPrivateKey reads.
func DeriveMLDSAPublicKey(seedBase64 string) (*mldsa65.PublicKey, error) {
	privateKey, err := ParseMLDSAPrivateKey(seedBase64)
	if err != nil {
		return nil, err
	}
	return privateKey.Public().(*mldsa65.PublicKey), nil
}
