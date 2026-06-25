import { sign } from "./signer/sign.js";

/** Production CDN/public host for signed image URLs. */
export const DEFAULT_PUBLIC_BASE_URL = "https://apis.knotree.com";

export interface ClientOptions {
  /** CDN/public host. Defaults to {@link DEFAULT_PUBLIC_BASE_URL}. */
  publicBaseURL?: string;
}

/**
 * Signs permanent public image URLs locally (no HTTP calls).
 */
export class KnotreeClient {
  private readonly keyID: string;
  private readonly secret: string;
  private readonly publicBaseURL: string;

  constructor(keyID: string, secret: string, options: ClientOptions = {}) {
    this.keyID = keyID;
    this.secret = secret;
    this.publicBaseURL = options.publicBaseURL ?? DEFAULT_PUBLIC_BASE_URL;
    validateConfig(this.keyID, this.secret, this.publicBaseURL);
  }

  /**
   * Returns a permanent public URL for imageID.
   */
  signImageURL(imageID: string): string {
    validateConfig(this.keyID, this.secret, this.publicBaseURL);
    if (!imageID) {
      throw new Error("imageID is required");
    }
    if (imageID.includes("/")) {
      throw new Error("imageID must not contain '/'");
    }

    const sig = sign(this.secret, imageID, this.keyID);
    const base = this.publicBaseURL.replace(/\/+$/, "");
    return `${base}/i/${imageID}/${this.keyID}/${sig}`;
  }
}

/**
 * Builds a signing client. keyID is the lookup prefix (ks_live_XXXXXXXX).
 * secret is the full plaintext ks_live_... string returned at key creation.
 */
export function createClient(
  keyID: string,
  secret: string,
  options: ClientOptions = {},
): KnotreeClient {
  return new KnotreeClient(keyID, secret, options);
}

function validateConfig(
  keyID: string,
  secret: string,
  publicBaseURL: string,
): void {
  if (!keyID) {
    throw new Error("keyID is required");
  }
  if (!secret) {
    throw new Error("secret is required");
  }
  if (!publicBaseURL) {
    throw new Error("publicBaseURL is required");
  }
}