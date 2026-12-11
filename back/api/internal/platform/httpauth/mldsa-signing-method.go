package httpauth

import (
	"errors"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/golang-jwt/jwt/v5"
)

// AlgMLDSA65 is the JOSE name of ML-DSA-65 (FIPS 204), the post-quantum signature of the access tokens.
const AlgMLDSA65 = "ML-DSA-65"

var ErrInvalidKeyType = errors.New("invalid ml-dsa-65 key type")

// SigningMethodMLDSA signs JWTs with ML-DSA-65: Sign takes a *mldsa65.PrivateKey and Verify a
// *mldsa65.PublicKey.
type SigningMethodMLDSA struct{}

var SigningMethodMLDSA65 = &SigningMethodMLDSA{}

func init() {
	jwt.RegisterSigningMethod(AlgMLDSA65, func() jwt.SigningMethod { return SigningMethodMLDSA65 })
}

func (m *SigningMethodMLDSA) Alg() string {
	return AlgMLDSA65
}

// Sign uses the hedged (randomized) variant that FIPS 204 recommends.
func (m *SigningMethodMLDSA) Sign(signingString string, key any) ([]byte, error) {
	privateKey, ok := key.(*mldsa65.PrivateKey)
	if !ok || privateKey == nil {
		return nil, ErrInvalidKeyType
	}
	sig := make([]byte, mldsa65.SignatureSize)
	if err := mldsa65.SignTo(privateKey, []byte(signingString), nil, true, sig); err != nil {
		return nil, err
	}
	return sig, nil
}

func (m *SigningMethodMLDSA) Verify(signingString string, sig []byte, key any) error {
	publicKey, ok := key.(*mldsa65.PublicKey)
	if !ok || publicKey == nil {
		return ErrInvalidKeyType
	}
	if len(sig) != mldsa65.SignatureSize || !mldsa65.Verify(publicKey, []byte(signingString), nil, sig) {
		return jwt.ErrSignatureInvalid
	}
	return nil
}
