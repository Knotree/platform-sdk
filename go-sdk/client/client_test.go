package client

import (
	"strings"
	"testing"

	"github.com/knotree/platform-sdk/go/signer"
	"github.com/stretchr/testify/require"
)

const (
	testSecret = "ks_live_ABC12345abcdefghijklmnopqrstuv"
	testKeyID  = "ks_live_ABC12345"
	testBase   = "https://apis.knotree.com"
)

func newTestClient(t *testing.T) *Client {
	t.Helper()
	c, err := New(testKeyID, testSecret, WithPublicBaseURL(testBase))
	require.NoError(t, err)
	return c
}

func TestSignImageURLBuildsCorrectShape(t *testing.T) {
	c := newTestClient(t)
	imageID := "img_abc123"

	url, err := c.SignImageURL(imageID)
	require.NoError(t, err)

	sig := signer.Sign(testSecret, imageID, testKeyID)
	require.Equal(t, testBase+"/i/"+imageID+"/"+testKeyID+"/"+sig, url)
}

func TestSignImageURLRejectsEmptyImageID(t *testing.T) {
	c := newTestClient(t)
	_, err := c.SignImageURL("")
	require.Error(t, err)
	require.Contains(t, err.Error(), "imageID")
}

func TestSignImageURLRejectsSlashInImageID(t *testing.T) {
	c := newTestClient(t)
	_, err := c.SignImageURL("img/bad")
	require.Error(t, err)
	require.Contains(t, err.Error(), "/")
}

func TestNewRejectsEmptyKeyID(t *testing.T) {
	_, err := New("", testSecret, WithPublicBaseURL(testBase))
	require.Error(t, err)
	require.Contains(t, err.Error(), "keyID")
}

func TestNewRejectsEmptySecret(t *testing.T) {
	_, err := New(testKeyID, "", WithPublicBaseURL(testBase))
	require.Error(t, err)
	require.Contains(t, err.Error(), "secret")
}

func TestNewUsesDefaultPublicBaseURL(t *testing.T) {
	c, err := New(testKeyID, testSecret)
	require.NoError(t, err)

	url, err := c.SignImageURL("img_abc123")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(url, DefaultPublicBaseURL+"/i/"))
}

func TestSignImageURLTrimsTrailingSlashOnBaseURL(t *testing.T) {
	c, err := New(testKeyID, testSecret, WithPublicBaseURL(testBase+"/"))
	require.NoError(t, err)

	url, err := c.SignImageURL("img_xyz")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(url, testBase+"/i/"))
	require.False(t, strings.Contains(url, "//i/"))
}