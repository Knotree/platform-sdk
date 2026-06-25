# Knotree Platform SDK (Go)

Go client for signing permanent public image URLs on the [Knotree](https://github.com/Knotree/platform-sdk) platform. Signing is performed locally with HMAC-SHA256 — no HTTP call to the Knotree API is required.

Compatible with the [Node.js / TypeScript SDK](../node-sdk) and the platform public delivery routes:

- `GET /i/{image_id}/{key_id}/{signature}`
- `GET /i/{image_id}/v/{variant}/{key_id}/{signature}`

**Repository:** [https://github.com/Knotree/platform-sdk](https://github.com/Knotree/platform-sdk)

## Features

- Sign permanent, tamper-evident public image URLs from your backend
- Sign named image variant URLs (e.g. optimized, thumbnail)
- Local HMAC signing — secrets never leave your server
- Low-level `signer` package for custom integrations and server-side verification
- Configurable public base URL for self-hosted or staging deployments

## Requirements

- Go 1.26 or later

## Install

```bash
go get github.com/knotree/platform-sdk/go
```

### Local development

When working against a checkout of this repository before publish, add a `replace` directive in your application's `go.mod`:

```go
replace github.com/knotree/platform-sdk/go => ../platform-sdk/go-sdk
```

## Signing keys

Create a signing key in the Knotree dashboard (**Project → Signing keys**). The plaintext secret is shown **once** at creation — store it securely (e.g. environment variable or secrets manager).

Each key has two values you need:

| Value | Description | Example |
| --- | --- | --- |
| **Key ID** | Lookup prefix embedded in the URL path | `ks_live_ABC12345` |
| **Secret** | Full plaintext signing secret | `ks_live_ABC12345abcdefghijklmnopqrstuv` |

Never commit secrets to source control or expose them in client-side code. Use this SDK only on trusted servers.

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/knotree/platform-sdk/go/client"
)

func main() {
	c, err := client.New(
		"ks_live_ABC12345",                       // key ID (lookup prefix)
		"ks_live_ABC12345abcdefghijklmnopqrstuv", // full plaintext secret
	)
	if err != nil {
		log.Fatal(err)
	}

	url, err := c.SignImageURL("img_abc123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(url)
	// https://apis.knotree.com/i/img_abc123/ks_live_ABC12345/<signature>
}
```

## Usage

### Sign an image URL

`SignImageURL` returns a permanent public URL for the given image ID:

```go
url, err := c.SignImageURL("img_abc123")
// https://apis.knotree.com/i/img_abc123/ks_live_ABC12345/<signature>
```

The `imageID` must be non-empty and must not contain `/`.

### Sign a variant URL

Use `SignImageVariantURL` when serving a named variant of an image (for example, a pre-generated optimized or thumbnail rendition):

```go
url, err := c.SignImageVariantURL("img_abc123", "optimized")
// https://apis.knotree.com/i/img_abc123/v/optimized/ks_live_ABC12345/<signature>
```

Both `imageID` and `variant` must be non-empty and must not contain `/`.

### Custom public base URL

The default public base URL is `https://apis.knotree.com`. Override it when your deployment uses a different `IMAGE_PUBLIC_BASE_URL` (staging, self-hosted CDN, etc.):

```go
c, err := client.New(
	keyID,
	secret,
	client.WithPublicBaseURL("https://cdn.example.com"),
)
```

Trailing slashes on the base URL are trimmed automatically.

## Packages

| Package | Import path | Purpose |
| --- | --- | --- |
| `client` | `github.com/knotree/platform-sdk/go/client` | High-level client for signing image and variant URLs |
| `signer` | `github.com/knotree/platform-sdk/go/signer` | Canonical strings, HMAC sign/verify primitives |

### `client` API

```go
// New builds a signing client. Returns an error if keyID, secret, or publicBaseURL is empty.
func New(keyID, secret string, opts ...Option) (*Client, error)

// SignImageURL returns a permanent public URL for imageID.
func (c *Client) SignImageURL(imageID string) (string, error)

// SignImageVariantURL returns a permanent public URL for a named variant.
func (c *Client) SignImageVariantURL(imageID, variant string) (string, error)

// WithPublicBaseURL sets the CDN/public host used by SignImageURL and SignImageVariantURL.
func WithPublicBaseURL(baseURL string) Option

// DefaultPublicBaseURL is the production CDN/public host.
const DefaultPublicBaseURL = "https://apis.knotree.com"
```

### `signer` API (low-level)

Use the `signer` package when you need direct access to the signing algorithm — for example, to verify signatures in your own middleware or to build tooling that mirrors server behavior.

```go
import "github.com/knotree/platform-sdk/go/signer"

// Image URL signing
sig := signer.Sign(secret, imageID, keyID)
ok := signer.Verify(secret, imageID, keyID, sig)

// Variant URL signing
sig := signer.SignVariant(secret, imageID, variant, keyID)
ok := signer.VerifyVariant(secret, imageID, variant, keyID, sig)

// Canonical signing strings (used internally; exposed for interoperability)
canonical := signer.Canonical(imageID, keyID)           // "GET\n/i/{imageID}/{keyID}"
canonical := signer.CanonicalVariant(imageID, variant, keyID) // "GET\n/i/{imageID}/v/{variant}/{keyID}"
```

## Signing algorithm

Signatures are computed as follows:

1. Build the canonical string (newline-separated):
   - Image: `GET\n/i/{imageID}/{keyID}`
   - Variant: `GET\n/i/{imageID}/v/{variant}/{keyID}`
2. Compute HMAC-SHA256 using the full plaintext secret as the key
3. Encode the digest as **base64url** (no padding)

Example canonical string for an image:

```
GET
/i/img_abc/ks_live_XXXXXXXX
```

The resulting URL embeds the signature as the final path segment. The Knotree platform verifies the signature before serving the image.

## Cross-SDK compatibility

This Go SDK produces URLs and signatures compatible with:

- The [Node.js / TypeScript SDK](../node-sdk) (`@knotree/platform-sdk`) for standard image URLs
- The Knotree platform public image delivery routes

When integrating across languages, use the same `keyID`, `secret`, `imageID`, and `publicBaseURL` to obtain identical URLs.

## Test

From the `go-sdk` directory:

```bash
go test ./...
```

## Related SDKs

| Language | Package | Path |
| --- | --- | --- |
| Go | `github.com/knotree/platform-sdk/go` | [`go-sdk/`](.) |
| Node.js / TypeScript | `@knotree/platform-sdk` | [`node-sdk/`](../node-sdk) |

## License

See the [platform-sdk repository](https://github.com/Knotree/platform-sdk) for license information.