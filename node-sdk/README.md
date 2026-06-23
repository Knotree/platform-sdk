# Knotree Platform SDK (Node.js / TypeScript)

TypeScript client for signing permanent public image URLs. Signing is local
HMAC — no HTTP call to the Knotree API.

Compatible with the Go SDK (`platform-sdk/go-sdk`) and the platform public
delivery route (`GET /i/{image_id}/{key_id}/{signature}`).

## Install

```bash
npm install @knotree/platform-sdk
```

Local development before publish:

```bash
npm install file:../platform-sdk/node-sdk
```

## Usage

Create a signing key in the Knotree dashboard (project → signing keys). The
plaintext secret is shown once at creation.

```typescript
import { createClient } from "@knotree/platform-sdk";

const client = createClient(
  "ks_live_ABC12345", // lookup prefix (key id)
  "ks_live_ABC12345abcdefghijklmnopqrstuv", // full plaintext secret
  { publicBaseURL: "https://images.example.com" },
);

const url = client.signImageURL("img_abc123");
// https://images.example.com/i/img_abc123/ks_live_ABC12345/<signature>
```

`publicBaseURL` must match your deployment's `IMAGE_PUBLIC_BASE_URL` (CDN host
that reverse-proxies to the API).

### Low-level signer

```typescript
import { canonical, sign, verify } from "@knotree/platform-sdk";

const sig = sign(secret, imageID, keyID);
verify(secret, imageID, keyID, sig); // true
```

## Requirements

- Node.js 18+

## Test

```bash
npm test
```

## Build

```bash
npm run build
```