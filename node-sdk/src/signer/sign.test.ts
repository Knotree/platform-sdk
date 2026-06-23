import { describe, expect, it } from "vitest";

import { canonical, sign, verify } from "./index.js";

const testSecret = "ks_live_ABC12345abcdefghijklmnopqrstuv";
const testKeyID = "ks_live_ABC12345";

describe("canonical", () => {
  it("matches the Go SDK format", () => {
    expect(canonical("img_abc", "ks_live_XXXXXXXX")).toBe(
      "GET\n/i/img_abc/ks_live_XXXXXXXX",
    );
  });
});

describe("sign / verify", () => {
  it("round-trips and produces valid base64url", () => {
    const imageID = "img_test123";
    const sig = sign(testSecret, imageID, testKeyID);

    expect(sig).toBeTruthy();
    expect(sig).toMatch(/^[A-Za-z0-9_-]+$/);
    expect(verify(testSecret, imageID, testKeyID, sig)).toBe(true);
  });

  it("matches Go SDK golden vector", () => {
    const imageID = "img_abc123";
    const sig = sign(testSecret, imageID, testKeyID);

    expect(sig).toBe("cdYbi4ZTx7xDoag33mN2SyHMagUc44reFPf4q1kjbK0");
    expect(verify(testSecret, imageID, testKeyID, sig)).toBe(true);
  });

  it("rejects tampered signatures", () => {
    const imageID = "img_test123";
    const sig = sign(testSecret, imageID, testKeyID);

    expect(verify(testSecret, imageID, testKeyID, `${sig}x`)).toBe(false);
    expect(verify(testSecret, "img_other", testKeyID, sig)).toBe(false);
  });
});