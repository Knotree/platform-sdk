package signer

import "fmt"

// Canonical builds the permanent signing string for an image URL.
// keyID is the lookup prefix (ks_live_XXXXXXXX).
func Canonical(imageID, keyID string) string {
	return fmt.Sprintf("GET\n/i/%s/%s", imageID, keyID)
}

// CanonicalVariant builds the signing string for a named image variant URL.
func CanonicalVariant(imageID, variant, keyID string) string {
	return fmt.Sprintf("GET\n/i/%s/v/%s/%s", imageID, variant, keyID)
}