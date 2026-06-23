/**
 * Builds the permanent signing string for an image URL.
 * keyID is the lookup prefix (ks_live_XXXXXXXX).
 */
export function canonical(imageID: string, keyID: string): string {
  return `GET\n/i/${imageID}/${keyID}`;
}