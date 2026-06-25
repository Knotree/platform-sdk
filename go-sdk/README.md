# Knotree Platform Go SDK

Go client for signing permanent public image URLs. Signing is local HMAC —
no HTTP call to the Knotree API.

## Install

```bash
go get github.com/knotree/platform-sdk/go
```

For local development before publish, add a `replace` directive in your
`go.mod`:

```go
replace github.com/knotree/platform-sdk/go => ../platform-sdk/go-sdk
```

## Usage

Create a signing key in the Knotree dashboard (project → signing keys). The
plaintext secret is shown once at creation.

```go
package main

import (
    "fmt"
    "log"

    "github.com/knotree/platform-sdk/go/client"
)

func main() {
    c, err := client.New(
        "ks_live_ABC12345",                       // lookup prefix (key id)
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

The default public base URL is `https://apis.knotree.com`. Override with
`WithPublicBaseURL` when your deployment uses a different `IMAGE_PUBLIC_BASE_URL`.

## Packages

| Package | Purpose |
| --- | --- |
| `client` | `New`, `SignImageURL`, `WithPublicBaseURL` |
| `signer` | Canonical string, HMAC sign/verify (used by the platform server) |

## Test

```bash
go test ./...
```