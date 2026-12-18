import { describe, expect, it } from "vitest";
import { formatHead, formatTime } from "./format";

describe("formatTime", () => {
  it("pads trimmed fractions to microseconds", () => {
    expect(formatTime("2026-12-16T21:50:22.41929Z")).toBe("21:50:22.419290");
  });

  it("handles timestamps without fraction", () => {
    expect(formatTime("2026-12-16T21:50:22Z")).toBe("21:50:22.000000");
  });

  it("returns unknown formats unchanged", () => {
    expect(formatTime("not a date")).toBe("not a date");
  });
});

describe("formatHead", () => {
  it("groups ethernet header fields", () => {
    expect(formatHead("c0e0182cf3c6f0d5bfe8f4fe86dd600c", 1)).toBe(
      "c0e0182cf3c6 f0d5bfe8f4fe 86dd 600c",
    );
  });

  it("leaves other link types untouched", () => {
    expect(formatHead("4500", 101)).toBe("4500");
  });
});