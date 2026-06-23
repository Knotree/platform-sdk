import { createHmac, timingSafeEqual } from "node:crypto";

import { canonical } from "./canonical.js";

/**
 * Computes the base64url HMAC-SHA256 signature for a permanent public image URL.
 * secret is the full plaintext ks_live_... string.
 */
export function sign(secret: string, imageID: string, keyID: string): string {
  return createHmac("sha256", secret)
    .update(canonical(imageID, keyID))
    .digest("base64url");
}

/**
 * Reports whether sig matches the expected signature.
 */
export function verify(
  secret: string,
  imageID: string,
  keyID: string,
  sig: string,
): boolean {
  const expected = sign(secret, imageID, keyID);
  if (expected.length !== sig.length) {
    return false;
  }
  return timingSafeEqual(Buffer.from(expected), Buffer.from(sig));
}