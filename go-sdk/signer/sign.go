package signer

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// Sign computes the base64url HMAC-SHA256 signature for a permanent
// public image URL. secret is the full plaintext ks_live_... string.
func Sign(secret, imageID, keyID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(Canonical(imageID, keyID)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// SignVariant computes the signature for a variant public image URL.
func SignVariant(secret, imageID, variant, keyID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(CanonicalVariant(imageID, variant, keyID)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// Verify reports whether sig matches the expected signature.
func Verify(secret, imageID, keyID, sig string) bool {
	expected := Sign(secret, imageID, keyID)
	if len(expected) != len(sig) {
		return false
	}
	return hmac.Equal([]byte(expected), []byte(sig))
}

// VerifyVariant reports whether sig matches the expected variant signature.
func VerifyVariant(secret, imageID, variant, keyID, sig string) bool {
	expected := SignVariant(secret, imageID, variant, keyID)
	if len(expected) != len(sig) {
		return false
	}
	return hmac.Equal([]byte(expected), []byte(sig))
}