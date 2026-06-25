import { describe, expect, it } from "vitest";

import {
  createClient,
  DEFAULT_PUBLIC_BASE_URL,
  KnotreeClient,
} from "./client.js";
import { sign } from "./signer/sign.js";

const testSecret = "ks_live_ABC12345abcdefghijklmnopqrstuv";
const testKeyID = "ks_live_ABC12345";
const testBase = "https://apis.knotree.com";

function newTestClient(): KnotreeClient {
  return createClient(testKeyID, testSecret, { publicBaseURL: testBase });
}

describe("KnotreeClient", () => {
  it("builds the correct URL shape", () => {
    const client = newTestClient();
    const imageID = "img_abc123";
    const url = client.signImageURL(imageID);
    const sig = sign(testSecret, imageID, testKeyID);

    expect(url).toBe(`${testBase}/i/${imageID}/${testKeyID}/${sig}`);
  });

  it("rejects empty imageID", () => {
    const client = newTestClient();
    expect(() => client.signImageURL("")).toThrow("imageID is required");
  });

  it("rejects slash in imageID", () => {
    const client = newTestClient();
    expect(() => client.signImageURL("img/bad")).toThrow(
      "imageID must not contain '/'",
    );
  });

  it("rejects empty keyID", () => {
    expect(() =>
      createClient("", testSecret, { publicBaseURL: testBase }),
    ).toThrow("keyID is required");
  });

  it("rejects empty secret", () => {
    expect(() =>
      createClient(testKeyID, "", { publicBaseURL: testBase }),
    ).toThrow("secret is required");
  });

  it("uses default publicBaseURL when omitted", () => {
    const client = createClient(testKeyID, testSecret);
    const url = client.signImageURL("img_abc123");

    expect(url.startsWith(`${DEFAULT_PUBLIC_BASE_URL}/i/`)).toBe(true);
  });

  it("rejects empty publicBaseURL", () => {
    expect(() => createClient(testKeyID, testSecret, { publicBaseURL: "" })).toThrow(
      "publicBaseURL is required",
    );
  });

  it("trims trailing slash on publicBaseURL", () => {
    const client = createClient(testKeyID, testSecret, {
      publicBaseURL: `${testBase}/`,
    });
    const url = client.signImageURL("img_xyz");

    expect(url.startsWith(`${testBase}/i/`)).toBe(true);
    expect(url.includes("//i/")).toBe(false);
  });
});