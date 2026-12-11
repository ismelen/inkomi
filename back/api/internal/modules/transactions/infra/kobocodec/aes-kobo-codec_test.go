package kobocodec_test

import (
	"encoding/base64"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/kobocodec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCodec(t *testing.T, secret string) *kobocodec.AESKoboCodec {
	t.Helper()

	codec, err := kobocodec.NewAESKoboCodec(secret)
	require.NoError(t, err)
	return codec
}

func TestAESKoboCodec_Encode_Link_DecodesBack(t *testing.T) {
	t.Parallel()

	// Arrange
	codec := newCodec(t, "secret")
	link := models.KoboLink{UserId: 42, Version: 3}

	// Act
	code, err := codec.Encode(link)
	require.NoError(t, err)
	decoded, decodeErr := codec.Decode(code)

	// Assert
	require.NoError(t, decodeErr)
	assert.Equal(t, link, decoded)
	assert.Len(t, code, 22)
}

func TestAESKoboCodec_Encode_DifferentVersions_DifferentCodes(t *testing.T) {
	t.Parallel()

	// Arrange
	codec := newCodec(t, "secret")

	// Act
	first, err := codec.Encode(models.KoboLink{UserId: 42, Version: 1})
	require.NoError(t, err)
	second, err := codec.Encode(models.KoboLink{UserId: 42, Version: 2})
	require.NoError(t, err)

	// Assert
	assert.NotEqual(t, first, second)
}

func TestAESKoboCodec_Decode_ForeignCodes_ReturnsErrInvalidKoboCode(t *testing.T) {
	t.Parallel()

	codec := newCodec(t, "secret")
	valid, err := codec.Encode(models.KoboLink{UserId: 42, Version: 1})
	require.NoError(t, err)
	foreign, err := newCodec(t, "other").Encode(models.KoboLink{UserId: 42, Version: 1})
	require.NoError(t, err)
	raw, err := base64.RawURLEncoding.DecodeString(valid)
	require.NoError(t, err)
	raw[0] ^= 1
	tampered := base64.RawURLEncoding.EncodeToString(raw)

	cases := []struct {
		name string
		code string
	}{
		{"Empty", ""},
		{"Too short", valid[:21]},
		{"Too long", valid + "A"},
		{"Not base64", "!!!!!!!!!!!!!!!!!!!!!!"},
		{"Other key", foreign},
		{"Tampered", tampered},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			_, err := codec.Decode(tc.code)

			// Assert
			assert.ErrorIs(t, err, models.ErrInvalidKoboCode)
		})
	}
}

func TestAESKoboCodec_Encode_OutOfRange_ReturnsError(t *testing.T) {
	t.Parallel()

	// Arrange
	codec := newCodec(t, "secret")

	// Act
	_, zeroUser := codec.Encode(models.KoboLink{UserId: 0, Version: 1})
	_, zeroVersion := codec.Encode(models.KoboLink{UserId: 1, Version: 0})

	// Assert
	assert.Error(t, zeroUser)
	assert.Error(t, zeroVersion)
}
