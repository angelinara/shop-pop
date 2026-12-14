import { describe, expect, it } from "vitest";
import { siteName } from "./site";

describe("siteName", () => {
  it("is Shop Pop", () => {
    expect(siteName).toBe("Shop Pop");
  });
});
