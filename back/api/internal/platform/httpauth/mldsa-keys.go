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

// ParseMLDSAPublicKey reads a public key from the base64 of its packed form.
func ParseMLDSAPublicKey(publicKeyBase64 string) (*mldsa65.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicKeyBase64))
	if err != nil {
		return nil, fmt.Errorf("decode ml-dsa-65 public key: %w", err)
	}
	var publicKey mldsa65.PublicKey
	if err := publicKey.UnmarshalBinary(raw); err != nil {
		return nil, fmt.Errorf("parse ml-dsa-65 public key: %w", err)
	}
	return &publicKey, nil
}

// EncodeMLDSAKeys returns the base64 forms ParseMLDSAPrivateKey and ParseMLDSAPublicKey read.
func EncodeMLDSAKeys(seed [mldsa65.SeedSize]byte) (privateKey string, publicKey string) {
	pk, _ := mldsa65.NewKeyFromSeed(&seed)
	return base64.StdEncoding.EncodeToString(seed[:]), base64.StdEncoding.EncodeToString(pk.Bytes())
}
