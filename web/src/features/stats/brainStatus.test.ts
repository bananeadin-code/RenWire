import { describe, expect, it } from "vitest";
import { deriveBrainStatus } from "./brainStatus";

describe("deriveBrainStatus", () => {
  it("is connecting before any response", () => {
    expect(deriveBrainStatus(0, 0)).toBe("connecting");
  });

  it("is disconnected when the brain never answered", () => {
    expect(deriveBrainStatus(0, 1000)).toBe("disconnected");
  });

  it("is connected when the last request succeeded", () => {
    expect(deriveBrainStatus(2000, 1000)).toBe("connected");
  });

  it("is disconnected when the last request failed after a success", () => {
    expect(deriveBrainStatus(1000, 2000)).toBe("disconnected");
  });
});