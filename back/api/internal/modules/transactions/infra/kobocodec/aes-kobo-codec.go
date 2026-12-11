package kobocodec

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
)

var _ ports.IKoboCodec = (*AESKoboCodec)(nil)

// magic fills the rest of the block: a code whose decrypted block doesn't end with it was not
// made with this key, and guessing one valid code takes about 2^64 tries.
var magic = [8]byte{'i', 'n', 'k', 'o', 'm', 'i', 'K', 'b'}

// AESKoboCodec encrypts userId, version and magic as one AES-256 block, so the code is 16 bytes:
// 22 base64url characters, short enough to type on a Kobo. Each (userId, version) has a single
// code, and the version changes when the user regenerates the link.
type AESKoboCodec struct {
	block cipher.Block
}

// NewAESKoboCodec derives its key from secret, so it doesn't need a secret of its own.
func NewAESKoboCodec(secret string) (*AESKoboCodec, error) {
	if secret == "" {
		return nil, fmt.Errorf("kobo codec: empty secret")
	}
	key := sha256.Sum256([]byte("inkomi-kobo:" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("kobo codec: %w", err)
	}
	return &AESKoboCodec{block: block}, nil
}

func (a *AESKoboCodec) Encode(link models.KoboLink) (string, error) {
	if link.UserId <= 0 || link.UserId > math.MaxUint32 || link.Version <= 0 || link.Version > math.MaxUint32 {
		return "", fmt.Errorf("kobo codec: link out of range: %+v", link)
	}

	var plain, sealed [aes.BlockSize]byte
	binary.BigEndian.PutUint32(plain[0:4], uint32(link.UserId))
	binary.BigEndian.PutUint32(plain[4:8], uint32(link.Version))
	copy(plain[8:], magic[:])
	a.block.Encrypt(sealed[:], plain[:])
	return base64.RawURLEncoding.EncodeToString(sealed[:]), nil
}

func (a *AESKoboCodec) Decode(code string) (models.KoboLink, error) {
	if len(code) != base64.RawURLEncoding.EncodedLen(aes.BlockSize) {
		return models.KoboLink{}, models.ErrInvalidKoboCode
	}
	sealed, err := base64.RawURLEncoding.DecodeString(code)
	if err != nil || len(sealed) != aes.BlockSize {
		return models.KoboLink{}, models.ErrInvalidKoboCode
	}

	var plain [aes.BlockSize]byte
	a.block.Decrypt(plain[:], sealed)
	if subtle.ConstantTimeCompare(plain[8:], magic[:]) != 1 {
		return models.KoboLink{}, models.ErrInvalidKoboCode
	}

	link := models.KoboLink{
		UserId:  int(binary.BigEndian.Uint32(plain[0:4])),
		Version: int(binary.BigEndian.Uint32(plain[4:8])),
	}
	if link.UserId == 0 || link.Version == 0 {
		return models.KoboLink{}, models.ErrInvalidKoboCode
	}
	return link, nil
}
