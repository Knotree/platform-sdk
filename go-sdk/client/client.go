package client

import (
	"errors"
	"fmt"
	"strings"

	"github.com/knotree/platform-sdk/go/signer"
)

// Client signs permanent public image URLs locally (no HTTP calls).
type Client struct {
	keyID         string
	secret        string
	publicBaseURL string
}

// New builds a signing client. keyID is the lookup prefix (ks_live_XXXXXXXX).
// secret is the full plaintext ks_live_... string returned at key creation.
func New(keyID, secret string, opts ...Option) (*Client, error) {
	c := &Client{keyID: keyID, secret: secret, publicBaseURL: DefaultPublicBaseURL}
	for _, opt := range opts {
		opt(c)
	}
	if err := c.validateConfig(); err != nil {
		return nil, err
	}
	return c, nil
}

// SignImageURL returns a permanent public URL for imageID.
func (c *Client) SignImageURL(imageID string) (string, error) {
	if err := c.validateConfig(); err != nil {
		return "", err
	}
	if imageID == "" {
		return "", errors.New("imageID is required")
	}
	if strings.Contains(imageID, "/") {
		return "", errors.New("imageID must not contain '/'")
	}

	sig := signer.Sign(c.secret, imageID, c.keyID)
	base := strings.TrimRight(c.publicBaseURL, "/")
	return fmt.Sprintf("%s/i/%s/%s/%s", base, imageID, c.keyID, sig), nil
}

// SignImageVariantURL returns a permanent public URL for a named variant.
func (c *Client) SignImageVariantURL(imageID, variant string) (string, error) {
	if err := c.validateConfig(); err != nil {
		return "", err
	}
	if imageID == "" {
		return "", errors.New("imageID is required")
	}
	if variant == "" {
		return "", errors.New("variant is required")
	}
	if strings.Contains(imageID, "/") || strings.Contains(variant, "/") {
		return "", errors.New("imageID and variant must not contain '/'")
	}

	sig := signer.SignVariant(c.secret, imageID, variant, c.keyID)
	base := strings.TrimRight(c.publicBaseURL, "/")
	return fmt.Sprintf("%s/i/%s/v/%s/%s/%s", base, imageID, variant, c.keyID, sig), nil
}

func (c *Client) validateConfig() error {
	if c.keyID == "" {
		return errors.New("keyID is required")
	}
	if c.secret == "" {
		return errors.New("secret is required")
	}
	if c.publicBaseURL == "" {
		return errors.New("publicBaseURL is required")
	}
	return nil
}