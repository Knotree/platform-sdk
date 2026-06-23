package signer

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSignVerifyRoundTrip(t *testing.T) {
	secret := "ks_live_ABC12345abcdefghijklmnopqrstuv"
	imageID := "img_test123"
	keyID := "ks_live_ABC12345"

	sig := Sign(secret, imageID, keyID)
	require.NotEmpty(t, sig)
	_, err := base64.RawURLEncoding.DecodeString(sig)
	require.NoError(t, err)
	require.True(t, Verify(secret, imageID, keyID, sig))
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	secret := "ks_live_ABC12345abcdefghijklmnopqrstuv"
	imageID := "img_test123"
	keyID := "ks_live_ABC12345"

	sig := Sign(secret, imageID, keyID)
	require.False(t, Verify(secret, imageID, keyID, sig+"x"))
	require.False(t, Verify(secret, "img_other", keyID, sig))
}

func TestCanonicalFormat(t *testing.T) {
	require.Equal(t, "GET\n/i/img_abc/ks_live_XXXXXXXX", Canonical("img_abc", "ks_live_XXXXXXXX"))
}